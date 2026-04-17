# Air Quality & Environment Dashboard Service

Course: PROG2005
Author: Christian Henriksen, Christian Dammen, Isak Varjord
Date: 17.04.2026


## Overview
This is a REST web service built in Go that provides configurable environment and air quality dashboards for countries. Dashboards aggregate live data from multiple open APIs and are populated on demand. Configurations and webhook registrations are stored persistently in Firebase Firestore and survive service restarts.

## Features
+ Registration of custom country information dashboard settings
+ Display dashboard information
    + Country info 
    + Weather data
    + Air quality
    + Currency exchange info
+ Webhooks
+ Notifications
+ Status check

---

## Endpoints
- "/envdash/v1/status/"
- "/envdash/v1/dashboards/"
- "/envdash/v1/registrations/"
- "/envdash/v1/notifications/"
- "/envdash/v1/auth/"

Any invalid route gives a 404 and a message to use the above endpoints.

---

## Deployment
Docker container is deployed with
```
sudo docker compose up -d --build
```

---

## Authentication
API usage:
To use the notifications, dashboards, and registrations endpoints, you must first obtain an API key from the authentication endpoint, since these endpoints are protected. The /envdash/v1/status/ endpoint is public and does not require a key.

The following HTTP methods can be performed for example in Postman:

- `POST` – Register a new client and receive an API key.
- `DELETE` – Revoke an existing API key.

### Register and obtain a key
**POST** `/envdash/v1/auth/`

Request body:
```json
{
  "name":  "my-client-app",
  "email": "user@example.com"
}
```

Response `201 Created`:
```json
{
  "key":       "sk-envdash-a3f9c2b1e847d056",
  "createdAt": "20250301 09:15"
}
```

### Delete a key
**DELETE** `/envdash/v1/auth/{key}`

Response: `204 No Content`


For git bash commandline:

```bash
curl -X POST http://localhost:8080/envdash/v1/auth/ \
  -H "Content-Type: application/json" \
  -d '{"name": "test-client", "email": "test@test.com"}'
```

Expected response:
```json
{
  "key": "sk-envdash-xxxxxxxxxxxx",
  "createdAt": "20260416 20:18"
}
```
Use this key in the X-API-Key header for all protected endpoints.

---

## Dependencies
REST Countries API  
Endpoint: http://129.241.150.113:8080/v3.1/  
Documentation: http://129.241.150.113:8080/  

Currency API  
Endpoint: http://129.241.150.113:9090/currency/  
Documentation: http://129.241.150.113:9090/  

Open-Meteo  
Documentation: https://open-meteo.com/en/features

OpenAQ v3  
Endpoint: https://api.openaq.org/v3  
Documentation: https://docs.openaq.org/  

Nominatim (OSM)  
Documentation: https://nominatim.org/release-docs/develop/api/Overview/

---

# Status endpoint
Shows the status of all external APIs, uptime, and wich version you are using.

### Request
```JSON
Method: GET
Path:   /envdash/v1/status/
```

### Endpoint
Endpoint looks like this:  
http://10.212.168.156:8080/countryinfo/v1/status/

A call with all APIs up will look like this 
```JSON
{
    "countries_api": 200,
    "meteo_api": 200,
    "openaq_api": 200,
    "nominatim_api": 200,
    "currency_api": 200,
    "version": "v1",
    "uptime": 31
}
```

---

# Registration endpoint
The registration endpoint can get called with GET, POST, PATCH, and DELETE.

## GET - specific
### Request
```JSON
Method: GET
Path:   /envdash/v1/registration?id={id here}
```

### Endpoint
Endpoint looks like this:  
http://10.212.168.156:8080/countryinfo/v1/registration?id=12386834275623409

### Response
```JSON
{
  "id": "1776275864987923600",
  "country": "Norway",
  "isoCode": "NO",
  "features": {
    "temperature": true,
    "precipitation": true,
    "airQuality": true,
    "capital": true,
    "coordinates": true,
    "population": true,
    "area": true,
    "targetCurrencies": [
      "EUR",
      "USD",
      "SEK"
    ]
  },
  "lastChange": "20260415 19:57"
}
```

## GET - all
### Request
```JSON
Method: GET
Path:   /envdash/v1/registration
```

### Endpoint
Endpoint looks like this:  
http://10.212.168.156:8080/countryinfo/v1/registration

### Response
A call with all APIs up will look like this
```JSON
[
  {
    "id": "1776275864987923600",
    "country": "Norway",
    "isoCode": "NO",
    "features": {
      "temperature": true,
      "precipitation": true,
      "airQuality": true,
      "capital": true,
      "coordinates": true,
      "population": true,
      "area": true,
      "targetCurrencies": [
        "EUR",
        "USD",
        "SEK"
      ]
    },
    "lastChange": "20260415 19:57"
  },
  {
    "id": "1776278506925982200",
    "country": "",
    "isoCode": "UK",
    "features": {
      "temperature": true,
      "precipitation": true,
      "airQuality": true,
      "capital": true,
      "coordinates": true,
      "population": true,
      "area": true,
      "targetCurrencies": [
        "EUR",
        "USD",
        "SEK"
      ]
    },
    "lastChange": "20260415 20:41"
  },
}
```

## POST
Creates new registration with info from body. Features can get turned on and off by switching the bool.
### Request
```JSON
Method: POST
Path:   /envdash/v1/registration
Body:
{
"country": "Norway",
"isoCode": "NO",
"features": {
"temperature": true,
"precipitation": true,
"airQuality": true,
"capital": true,
"coordinates": true,
"population": true,
"area": true,
"targetCurrencies": [
"EUR",
"USD",
"SEK"
]
}
}
```

### Endpoint



Endpoint looks like this:
http://10.212.168.156:8080/countryinfo/v1/registration


### Response
```JSON
{
  "id": "1776280001234567890",
  "country": "Norway",
  "isoCode": "NO",
  "features": {
    "temperature": true,
    "precipitation": true,
    "airQuality": true,
    "capital": true,
    "coordinates": true,
    "population": true,
    "area": true,
    "targetCurrencies": [
      "EUR",
      "USD",
      "SEK"
    ]
  },
  "lastChange": "20260417 14:22"
}
```

# PATCH
Change a registration by providing the attruibutes and what you want them changed too in body.
### Request
```json
Method: PATCH
Path:   /envdash/v1/registration?id={id here}
Body:
{
"country": "Sweden",
"features": {
"temperature": false
]
}
```

### Endpoint

Endpoint looks like this:
http://10.212.168.156:8080/countryinfo/v1/registration?id=1776275864987923600

### Response

```json
{
  "id": "1776275864987923600",
  "country": "Norway",
  "isoCode": "NO",
  "features": {
    "temperature": true,
    "precipitation": false,
    "airQuality": true,
    "capital": true,
    "coordinates": true,
    "population": true,
    "area": true,
    "targetCurrencies": [
      "EUR",
      "USD"
    ]
  },
  "lastChange": "20260417 14:45"
}
```
## DELETE
Deletes a specific registration

### Request
```JSON
Method: DELETE
Path:   /envdash/v1/registration?id={id here}
```
### Endpoint
Endpoint looks like this:
http://10.212.168.156:8080/countryinfo/v1/registration?id=1776275864987923600







# Dashboard endpoint
Gets information requested from extrenal APIs or the cache and returns it.

### Request
```JSON
Method: GET
Path:   /envdash/v1/dashboard?id={id here}
```

### Endpoint
Endpoint looks like this:  
http://10.212.168.156:8080/emvdash/v1/dashboard?id=02357027562905

### Response
```JSON
{{
  "country": "England",
  "isoCode": "GB",
  "features": {
    "temperature": 5.757142857142857,
    "precipitation": 0.7999999999999999,        
    "airQuality": {
      "pm25": 8,
      "pm10": 0,
      "level": "Good"
    },
    "capital": "London",
    "coordinates": {
      "latitude": 54,
      "longitude": -2
    },
    "population": 67215293,
    "area": 242900,
    "targetCurrencies": {
      "EUR": 1.149942,
      "SEK": 12.445741,
      "USD": 1.356709
    }
  },
  "lastRetrieval": "20260417 02:05"
}

}

```
---

# Notification endpoint
The notification endpoint is used to register, retrieve, list, and delete webhook notifications.

## GET - all
### Request
```JSON
Method: GET
Path:   /envdash/v1/notifications/
```

### Endpoint
Endpoint looks like this:  
[http://10.212.168.156:8080/envdash/v1/notifications/](http://10.212.168.156:8080/envdash/v1/notifications/)

### Response
```JSON
[
  {
    "id": "8bfbc3aa03df7c29",
    "url": "https://webhook.site/unique-id",
    "country": "DK",
    "event": "REGISTER"
  }
]
```

## GET - specific
### Request
```JSON
Method: GET
Path:   /envdash/v1/notifications/{id}
```

### Endpoint
Endpoint looks like this:  
[http://10.212.168.156:8080/envdash/v1/notifications/8bfbc3aa03df7c29](http://10.212.168.156:8080/envdash/v1/notifications/8bfbc3aa03df7c29)

### Response
```JSON
{
  "id": "8bfbc3aa03df7c29",
  "url": "https://webhook.site/unique-id",
  "country": "DK",
  "event": "REGISTER"
}
```

## POST
Creates a new notification registration.

### Request
```JSON
Method: POST
Path:   /envdash/v1/notifications/
Body:
{
  "url": "https://webhook.site/unique-id",
  "country": "DK",
  "event": "REGISTER"
}
```

### Endpoint
Endpoint looks like this:  
[http://10.212.168.156:8080/envdash/v1/notifications/](http://10.212.168.156:8080/envdash/v1/notifications/)

### Response
```JSON
{
  "id": "some-notification-id"
}
```

## DELETE
Deletes a specific notification.

### Request
```JSON
Method: DELETE
Path:   /envdash/v1/notifications/{id}
```

### Endpoint
Endpoint looks like this:  
[http://10.212.168.156:8080/envdash/v1/notifications/8bfbc3aa03df7c29](http://10.212.168.156:8080/envdash/v1/notifications/8bfbc3aa03df7c29)

### Response
A successful delete returns `204 No Content`.


```

### Choices
This section is dedicated to explain choices made and assumptions taken for the assignment.

We did not use http.statuserrors in buildDashboard function as this would write over intended output of partially finished requests. It would also not correctly explain that everything else works as intended and not show where the fault lies unless error messages of where is given with it. This could reveal inner workings of the code and also helped lead us towards this choice.

In the assignment it was statet for OpenAQ v3 to query for monitoring stations within 50 km. This however goes against documention of the api which explains of a limited 25km radius search. That is why we used the documentaion instead and set the const for radius search to 25km.


### AI Assistance

We have used AI for code generation at places we struggled to make the syntax and logic ourselves. This was done for all tests and for certain parts of handler functions. Apart from that it was used for helping setting up API fetches and to wrap correct structs such as airquality mapping sensorID. Also to debug airquality which is how we found the mapping error. It was also used in dashboardhandler to help map out if statements structuring to handle all cases to avoid slip up. For the notifications endpoint, AI was used to better understand the logic of webhooks and to provide instructions on where the different parts of the functionality needed to go for the endpoint to work. In registrations some AI was used for debugging type missmatches. AI was also used for error handling. AI code generation was used in general throughout all the code for help with syntax.

For these purposes the AI was very useful as it assisted us where we fell short. It was not very useful and needed a lot of guidance for more advanced tasks such as debugging. It was also useful for production of logging code to create these chunks of text.



---

## Contributions
+ Registration: Ch. Dammen
+ Dashboards: Ch. Henriksen
+ Notifications: Isak
+ Authentication: Isak
+ StatusHandler: Ch. Dammen, Isak
+ Database/Firebase: Ch. Dammen, Ch. Henriksen
+ Cache: Ch. Dammen
+ api fetching: Ch. Henriksen
+ Internal: Ch. Dammen
+ Webhook: Isak
+ Testing: Ch. Henriksen, Isak
+ README: Ch. Dammen, Isak, Ch. Henriksen
+ Errors: Ch.D Dammen, Ch. Henriksen, Isak
+ Build/Deploy: Ch. Dammen


