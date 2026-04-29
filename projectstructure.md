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
        │
        ├── static/
        │   └── css/
        │       └── styles.css
        │
        └── README.md