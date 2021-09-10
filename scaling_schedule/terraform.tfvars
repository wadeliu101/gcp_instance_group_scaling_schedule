scaling_schedules = [
  {
    disabled              = false
    duration_sec          = 37800 // 630 minutes
    min_required_replicas = 11
    name                  = "working-hours"
    schedule              = "00 8 * * * 2021"
    time_zone             = "Asia/Taipei"
  }
]