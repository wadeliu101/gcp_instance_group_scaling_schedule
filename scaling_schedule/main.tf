resource "google_compute_region_autoscaler" "autoscaler" {
  name   = "ttpush-mgt"
  region = "asia-east1"
  target = "https://www.googleapis.com/compute/v1/projects/ttpush-310707/regions/asia-east1/instanceGroupManagers/ttpush-mgt"

  autoscaling_policy {
    scale_in_control {
      time_window_sec = 600

      max_scaled_in_replicas {
        fixed   = 0
        percent = 30
      }
    }

    cpu_utilization {
      target = 0.7
    }

    min_replicas    = 2
    max_replicas    = 20
    cooldown_period = 30

    dynamic "scaling_schedules" {
      for_each = var.scaling_schedules
      content {
        disabled              = scaling_schedules.value["disabled"]
        duration_sec          = scaling_schedules.value["duration_sec"]
        min_required_replicas = scaling_schedules.value["min_required_replicas"]
        name                  = scaling_schedules.value["name"]
        schedule              = scaling_schedules.value["schedule"]
        time_zone             = scaling_schedules.value["time_zone"]
      }
    }
  }
}
