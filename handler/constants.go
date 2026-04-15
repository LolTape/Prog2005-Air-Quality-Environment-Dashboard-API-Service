package handler

// URL Paths as constants (for easier debugging and switching between development and production environment)
const DEFAULT_PATH = "/"
const STATUS_PATH = "/countryinfo/v1/status/"
const INFO_PATH = "/countryinfo/v1/info/{p1}"
const EXCHANGE_PATH = "/countryinfo/v1/exchange/{p1}"
const DASHBOARDS_PATH = "/envdash/v1/dashboards/{p1}"
const REGISTRATION_PATH = "/countryinfo/v1/registration"
const NOTIFICATIONS_PATH = "/envdash/v1/notifications/"

// openAQ API constants
const openAQ_Radius_Meters = 25000
const openAQ_location_limit = 100
const openAQ_latest_rows_limit = 100
