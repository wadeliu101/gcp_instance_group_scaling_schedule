package main

import (
	"context"
	"flag"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"strings"
	"terraform-exec/ent"
	"terraform-exec/ent/modactivityarticle"
	"terraform-exec/ent/modactivitybasic"
	"terraform-exec/ent/modpushsettings"
	"time"

	"entgo.io/ent/dialect/sql"
	_ "github.com/go-sql-driver/mysql"
	"github.com/hashicorp/hcl/v2/hclwrite"
	"github.com/hashicorp/terraform-exec/tfexec"
	"github.com/hashicorp/terraform-exec/tfinstall"
	"github.com/sirupsen/logrus"
	"github.com/zclconf/go-cty/cty"
	"go.elastic.co/ecslogrus"
	"gopkg.in/yaml.v2"
)

var cfg *Config
var client *ent.Client
var log *logrus.Logger
var err error

type Config struct {
	Port                int   `yaml:"port"`
	GrabGoldCoinSize    int64 `yaml:"grab_gold_coin_size"`
	NormalPushSize      int64 `yaml:"normal_push_size"`
	DefaultScheduleList []struct {
		DurationSec         int    `yaml:"duration_sec"`
		MinRequiredReplicas int    `yaml:"min_required_replicas"`
		Schedule            string `yaml:"schedule"`
	} `yaml:"default_schedule_list"`
	DB struct {
		Host     string `yaml:"host"`
		User     string `yaml:"user"`
		Password string `yaml:"password"`
	} `yaml:"db"`
}

func init() {
	log = logrus.New()
	cfgPath, err := ParseFlags()
	if err != nil {
		log.Fatal(err)
	}
	cfg, err = NewConfig(cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	f, err := os.OpenFile("logs.json", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		log.Fatal(err)
	}
	log.SetOutput(f)
	log.SetFormatter(&ecslogrus.Formatter{})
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
	client, err = db_open()
	if err != nil {
		log.Fatalf("failed opening connection to mysql: %v", err)
	}
	defer client.Close()

	http.HandleFunc("/", schedules)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", cfg.Port), nil))
}

func schedules(w http.ResponseWriter, r *http.Request) {
	taiwan_timezone, _ := time.LoadLocation("Asia/Taipei")

	push_settings, err := client.ModPushSettings.Query().WithModActivityArticle(func(maaq *ent.ModActivityArticleQuery) {
		maaq.WithModActivityBasic()
	}).Where(modpushsettings.IPushTimeGTE(uint64(time.Now().Add(time.Minute*-10).In(taiwan_timezone).Unix())), modpushsettings.IPushTargetNEQ(modpushsettings.IPushTarget5)).All(context.Background())

	if err != nil {
		log.Fatalf("%v", err)
	}

	articles, err := client.ModActivityBasic.Query().Where(modactivitybasic.ITypeEQ(modactivitybasic.IType6)).QueryModActivityArticle().Where(modactivityarticle.IOnLineTimeGTE(uint64(time.Now().Add(time.Minute * -10).In(taiwan_timezone).Unix()))).All(context.Background())

	if err != nil {
		log.Fatalf("%v", err)
	}

	scaling_schedules := []cty.Value{}

	for index, default_schedule := range cfg.DefaultScheduleList {
		scaling_schedules = append(scaling_schedules, cty.ObjectVal(map[string]cty.Value{
			"disabled":              cty.BoolVal(false),
			"duration_sec":          cty.NumberIntVal(int64(default_schedule.DurationSec)),
			"min_required_replicas": cty.NumberIntVal(int64(default_schedule.MinRequiredReplicas)),
			"name":                  cty.StringVal("default-schedule-" + strconv.Itoa(index)),
			"schedule":              cty.StringVal(default_schedule.Schedule + " " + strconv.Itoa(time.Now().In(taiwan_timezone).Year())),
			"time_zone":             cty.StringVal("Asia/Taipei"),
		}))
	}

	skip_articles_id := map[uint64]bool{}

	for _, article := range articles {
		cron_time := time.Unix(int64(article.IOnLineTime), 0).In(taiwan_timezone).Add(-time.Minute * 5)

		scaling_schedules = append(scaling_schedules, cty.ObjectVal(map[string]cty.Value{
			"disabled":              cty.BoolVal(false),
			"duration_sec":          cty.NumberIntVal(int64(time.Minute / time.Second * 15)),
			"min_required_replicas": cty.NumberIntVal(cfg.GrabGoldCoinSize),
			"name":                  cty.StringVal("grab-gold-coins-article-" + strconv.Itoa(int(article.ID))),
			"schedule":              cty.StringVal(fmt.Sprintf("%d %d %d %d * %d", cron_time.Minute(), cron_time.Hour(), cron_time.Day(), cron_time.Month(), cron_time.Year())),
			"time_zone":             cty.StringVal("Asia/Taipei"),
		}))

		log.Info(fmt.Sprintf("schedule of article %d will start at %d/%d/%d %d:%d with pool size %d", article.ID, cron_time.Year(), cron_time.Month(), cron_time.Day(), cron_time.Hour(), cron_time.Minute(), cfg.GrabGoldCoinSize))

		skip_articles_id[article.ID] = true
	}

	for _, push_setting := range push_settings {
		article := push_setting.Edges.ModActivityArticle
		if article == nil || skip_articles_id[article.ID] {
			continue
		}

		basic := article.Edges.ModActivityBasic
		cron_time := time.Unix(int64(push_setting.IPushTime), 0).In(taiwan_timezone).Add(-time.Minute * 5)

		if len(basic) > 0 && basic[0].IType == modactivitybasic.IType6 {
			scaling_schedules = append(scaling_schedules, cty.ObjectVal(map[string]cty.Value{
				"disabled":              cty.BoolVal(false),
				"duration_sec":          cty.NumberIntVal(int64(time.Minute / time.Second * 15)),
				"min_required_replicas": cty.NumberIntVal(cfg.GrabGoldCoinSize),
				"name":                  cty.StringVal("grab-gold-coins-" + strconv.Itoa(int(push_setting.ID))),
				"schedule":              cty.StringVal(fmt.Sprintf("%d %d %d %d * %d", cron_time.Minute(), cron_time.Hour(), cron_time.Day(), cron_time.Month(), cron_time.Year())),
				"time_zone":             cty.StringVal("Asia/Taipei"),
			}))

			log.Info(fmt.Sprintf("schedule of push notification %d will start at %d/%d/%d %d:%d with pool size %d", push_setting.ID, cron_time.Year(), cron_time.Month(), cron_time.Day(), cron_time.Hour(), cron_time.Minute(), cfg.GrabGoldCoinSize))
		} else {
			scaling_schedules = append(scaling_schedules, cty.ObjectVal(map[string]cty.Value{
				"disabled":              cty.BoolVal(false),
				"duration_sec":          cty.NumberIntVal(int64(time.Minute / time.Second * 10)),
				"min_required_replicas": cty.NumberIntVal(cfg.NormalPushSize),
				"name":                  cty.StringVal("normal-push-" + strconv.Itoa(int(push_setting.ID))),
				"schedule":              cty.StringVal(fmt.Sprintf("%d %d %d %d * %d", cron_time.Minute(), cron_time.Hour(), cron_time.Day(), cron_time.Month(), cron_time.Year())),
				"time_zone":             cty.StringVal("Asia/Taipei"),
			}))

			log.Info(fmt.Sprintf("schedule of push notification %d will start at %d/%d/%d %d:%d with pool size %d", push_setting.ID, cron_time.Year(), cron_time.Month(), cron_time.Day(), cron_time.Hour(), cron_time.Minute(), cfg.NormalPushSize))
		}
	}

	if len(scaling_schedules) <= 0 {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
		return
	}

	err = terraform_exec("./scaling_schedule", "scaling_schedules", scaling_schedules)

	if err != nil {
		log.Fatalf("%v", err)
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

func db_open() (*ent.Client, error) {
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

func terraform_exec(workingDir string, variable_key string, variable_value []cty.Value) error {
	tmpDir, err := ioutil.TempDir(workingDir, "tfinstall")
	if err != nil {
		return fmt.Errorf("error creating temp dir: %s", err)
	}
	defer os.RemoveAll(tmpDir)
	execPath, err := tfinstall.Find(context.Background(), tfinstall.LatestVersion("", true))
	if err != nil {
		return fmt.Errorf("error locating Terraform binary: %s", err)
	}

	tf, err := tfexec.NewTerraform(workingDir, execPath)
	if err != nil {
		return fmt.Errorf("error running NewTerraform: %s", err)
	}

	err = tf.Init(context.Background(), tfexec.Upgrade(true))
	if err != nil {
		return fmt.Errorf("error running Init: %s", err)
	}

	f := hclwrite.NewEmptyFile()
	rootBody := f.Body()
	rootBody.SetAttributeValue(variable_key, cty.ListVal(variable_value))

	tfvar := strings.ReplaceAll(string(f.Bytes()), " = ", "=")

	err = tf.Apply(context.Background(), tfexec.Var(tfvar))

	if err != nil {
		return fmt.Errorf("error running Apply: %s", err)
	}
	return nil
}
