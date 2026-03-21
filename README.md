# Augmented Country Information Service

Course: PROG2005
Author: Christian Henriksen
Date: 26.02.2026


## Overview
This service provides information about countries. It is implemented in Go and communicates with external APIs to fetch country and currency data

## Features
Retrieve information about a country
Get Exchange rate for base currency to bordering countries
Check service status
Error Handling

## Endpoints
GET /countryinfo/v1/status
GET /countryinfo/v1/info/{countryCode}
GET /countryinfo/v1/exchange/{countryCode}

Any invalid route gives a 404 and a message to use the above endpoints

## Structure of code
```
assignement_1/
├── README.md
├── go.mod
├── handler
│   ├── ExchangeHandler.go
│   ├── InfoHandler.go
│   ├── StatusHandler.go
│   ├── constants.go
│   └── defaultHandler.go
├── main.go
├── structs
│   └── structs.go
└── utils
    ├── functions.go
    └── globals.go
```


## Requirements
Go 1.25
Internett access to external APIs

## Running locally
you can run main.go through terminal or ide as long as it is within the shared folder as the rest of the project and the project is cloned at full from github or copied.


## Deployment
The service is deployed at Render. The following link can be used to access it:
https://augmented-country-information-service.onrender.com


## Dependencies
REST Countries API
Endpoint: http://129.241.150.113:8080/v3.1/
Documentation: http://129.241.150.113:8080/

Currency API
Endpoint: http://129.241.150.113:9090/currency/
Documentation: http://129.241.150.113:9090/


## License 
This project is for educational purposes as part of the **PROG2005 Cloud Technologies course**.



## Use of AI
For this program I used AI to help get a better understanding of the given assignement, planning for my approuch and for debugging.



