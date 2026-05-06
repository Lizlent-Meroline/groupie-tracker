# Groupie Tracker

## Description

> Groupie Tracker is a web application that allows users to view and explore information about bands and artists. The application fetches data from an API that contains information about artists, locations, dates, and the relations between them. The goal is to create a user-friendly website that displays the data through visualizations (clickable cards).

## Features

- Fetch data from the API
- Display artist information
- Display concert locations and dates
- Create event/actions and communicate with the server
- Error handling and error pages
- Responsive and mobile-friendly design

## Technologies Used

- Go
- HTML/CSS
- RESTful API

## Installation

1. Clone the repository:  
```
git clone https://learn.zone01kisumu.ke/git/mlizlent/groupie-tracker.git
```


2. Install Go if you haven't already:
- [Download Go](https://golang.org/dl/)
- [Install Go](https://golang.org/doc/install)

3. Run the application:  
```
cd groupie-tracker
go run .
```


## Usage

1. Open your web browser and navigate to `http://localhost:8080`.

2. Explore the various pages and visualizations to view artist information and concert details.

3. Test the event/action by triggering a client call to the server.

## Project Structure  
```
groupie-tracker/
│
├── main.go              # Entry point (routes + server)
│
├── api.go               # All API fetching logic
├── models.go            # All structs
├── services.go          # Aggregation + search logic
├── handlers.go          # HTTP handlers
│
├── templates/
│   ├── base.html
│   ├── index.html
│   ├── artist.html
│   └── error.html
├── static/
│   └── css/
│       └── styles.css
└── README.md
```
## Authors
- **Meroline Lizlent**
- **Steve Omollo**
- **Michael Nyawade**
