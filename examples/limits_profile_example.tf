terraform {
  required_providers {
    specifai = {
      source = "specifai-net/specifai"
    }
  }
}

provider "specifai" {
  region = "eu-west-1"
}

# Create a limits profile that restricts resource usage for a set of users
resource "specifai_quicksight_limits_profile" "restricted" {
  profile_name = "restricted-users"
  description  = "Limits profile for restricted users with reduced storage and session time"

  resource_limit {
    resource_type = "AGENT_HOURS"
    max_value     = 4
    unit          = "HOURS"
  }

  resource_limit {
    resource_type = "INDEX_STORAGE"
    max_value     = 10
    unit          = "GB"
  }
}

# Assign the limits profile to an individual user
resource "specifai_quicksight_limits_profile_assignment" "user_restricted" {
  profile_arn   = specifai_quicksight_limits_profile.restricted.arn
  principal_arn = "arn:aws:quicksight:eu-west-1:296896140035:user/default/quicksight_sso/j.meulendijks@specifai.eu"
}

# Assign the limits profile to a group (all group members inherit the limits)
resource "specifai_quicksight_limits_profile_assignment" "group_restricted" {
  profile_arn   = specifai_quicksight_limits_profile.restricted.arn
  principal_arn = "arn:aws:quicksight:eu-west-1:296896140035:group/default/restricted-users-group"
}

# Read back the profile via data source
data "specifai_quicksight_limits_profile" "restricted" {
  profile_id = specifai_quicksight_limits_profile.restricted.profile_id
}

output "profile_arn" {
  value = specifai_quicksight_limits_profile.restricted.arn
}

output "profile_id" {
  value = specifai_quicksight_limits_profile.restricted.profile_id
}
