package main

import (
	"context"
	"flag"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"terraform-exec/ent"
	"terraform-exec/ent/modactivityarticle"
	"terraform-exec/ent/modactivitybasic"
	"time"

	"entgo.io/ent/dialect/sql"
	_ "github.com/go-sql-driver/mysql"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/hashicorp/terraform-exec/tfexec"
	"github.com/hashicorp/terraform-exec/tfinstall"
	"github.com/zclconf/go-cty/cty"
	"gopkg.in/yaml.v2"
)

var cfg *Config

type Config struct {
	Port             int   `yaml:"port"`
	WorkHoursSize    int64 `yaml:"work_hours_size"`
	GrabGoldCoinSize int64 `yaml:"grab_gold_coin_size"`
	DB               struct {
		Host     string `yaml:"host"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
	} `yaml:"db"`
}

func init() {
	cfgPath, err := ParseFlags()
	if err != nil {
		log.Fatal(err)
	}
	cfg, err = NewConfig(cfgPath)
	if err != nil {
		log.Fatal(err)
	}
}

func NewConfig(configPath string) (*Config, error) {
	config := &Config{}

	file, err := os.Open(configPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	d := yaml.NewDecoder(file)

	if err := d.Decode(&config); err != nil {
		return nil, err
	}

	return config, nil
}

func ValidateConfigPath(path string) error {
	s, err := os.Stat(path)
	if err != nil {
		return err
	}
	if s.IsDir() {
		return fmt.Errorf("'%s' is a directory, not a normal file", path)
	}
	return nil
}

func ParseFlags() (string, error) {
	var configPath string

	flag.StringVar(&configPath, "config", "./config.yml", "path to config file")

	flag.Parse()

	if err := ValidateConfigPath(configPath); err != nil {
		return "", err
	}

	return configPath, nil
}

func main() {
	http.HandleFunc("/", schedules)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", cfg.Port), nil))
}

func schedules(w http.ResponseWriter, r *http.Request) {
	client, err := Open()
	if err != nil {
		log.Fatalf("failed opening connection to mysql: %v", err)
	}
	defer client.Close()

	taiwan_timezone, _ := time.LoadLocation("Asia/Taipei")
	articles, err := client.ModActivityBasic.Query().Where(modactivitybasic.ITypeEQ(modactivitybasic.IType6)).QueryOwner().Where(modactivityarticle.IOnLineTimeGTE(uint64(time.Now().In(taiwan_timezone).Unix()))).All(context.Background())

	if err != nil {
		log.Fatalf("%v", err)
	}

	scaling_schedules := []cty.Value{
		cty.ObjectVal(map[string]cty.Value{
			"disabled":              cty.BoolVal(false),
			"duration_sec":          cty.NumberIntVal(52200),
			"min_required_replicas": cty.NumberIntVal(cfg.WorkHoursSize),
			"name":                  cty.StringVal("work-hours"),
			"schedule":              cty.StringVal("30 7 * * * " + strconv.Itoa(time.Now().In(taiwan_timezone).Year())),
			"time_zone":             cty.StringVal("Asia/Taipei"),
		}),
	}

	for index, article := range articles {
		online_time := time.Unix(int64(article.IOnLineTime), 0).In(taiwan_timezone)

		cron_time := online_time.Add(-time.Minute * 10)

		scaling_schedule := cty.ObjectVal(map[string]cty.Value{
			"disabled":              cty.BoolVal(false),
			"duration_sec":          cty.NumberIntVal(int64(time.Minute / time.Second * 40)),
			"min_required_replicas": cty.NumberIntVal(cfg.GrabGoldCoinSize),
			"name":                  cty.StringVal("grab-gold-coins-" + strconv.Itoa(index)),
			"schedule":              cty.StringVal(fmt.Sprintf("%d %d %d %d * %d", cron_time.Minute(), cron_time.Hour(), cron_time.Day(), cron_time.Month(), cron_time.Year())),
			"time_zone":             cty.StringVal("Asia/Taipei"),
		})

		scaling_schedules = append(scaling_schedules, scaling_schedule)

		log.Printf("schedule of article %d will start at %d/%d/%d %d:%d", article.ID, cron_time.Year(), cron_time.Month(), cron_time.Day(), cron_time.Hour(), cron_time.Minute())
	}

	tmpDir, err := ioutil.TempDir("", "tfinstall")
	if err != nil {
		log.Fatalf("error creating temp dir: %s", err)
	}
	defer os.RemoveAll(tmpDir)

	execPath, err := tfinstall.Find(context.Background(), tfinstall.LatestVersion(tmpDir, false))
	if err != nil {
		log.Fatalf("error locating Terraform binary: %s", err)
	}

	workingDir := "./scaling_schedule"
	tf, err := tfexec.NewTerraform(workingDir, execPath)
	if err != nil {
		log.Fatalf("error running NewTerraform: %s", err)
	}

	err = tf.Init(context.Background(), tfexec.Upgrade(true))
	if err != nil {
		log.Fatalf("error running Init: %s", err)
	}

	f := hclwrite.NewEmptyFile()
	rootBody := f.Body()
	rootBody.SetAttributeValue("scaling_schedules", cty.ListVal(scaling_schedules))

	tfvar := strings.ReplaceAll(string(f.Bytes()), " = ", "=")

	err = tf.Apply(context.Background(), tfexec.Var(tfvar))

	if err != nil {
		log.Fatalf("error running Apply: %s", err)
	}
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func Open() (*ent.Client, error) {
	drv, err := sql.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:3306)/ttpmanagement?parseTime=True", cfg.DB.User, cfg.DB.Password, cfg.DB.Host))
	if err != nil {
		return nil, err
	}
	// Get the underlying sql.DB object of the driver.
	db := drv.DB()
	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(100)
	db.SetConnMaxLifetime(time.Hour)
	return ent.NewClient(ent.Driver(drv)), nil
}
