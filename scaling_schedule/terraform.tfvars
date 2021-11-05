scaling_schedules = [
  {
    disabled              = false
    duration_sec          = 52200
    min_required_replicas = 4
    name                  = "working-hours"
    schedule              = "30 7 * * * 2021"
    time_zone             = "Asia/Taipei"
  }
]