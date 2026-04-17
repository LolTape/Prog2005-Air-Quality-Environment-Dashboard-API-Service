package handler

// URL Paths as constants (for easier debugging and switching between development and production environment)
const DEFAULT_PATH = "/"
const STATUS_PATH = "/envdash/v1/status/"
const DASHBOARDS_PATH = "/envdash/v1/dashboards/"
const REGISTRATION_PATH = "/envdash/v1/registrations/"
const NOTIFICATIONS_PATH = "/envdash/v1/notifications/"
const AUTH_PATH = "/envdash/v1/auth/"

const DashBoardsUse = "To use this service u need id: /envdash/v1/dashboards/{id}\nOnly works with GET\n"
const RegIdNotFound = "error: configuration with the given id not found, try another id"
