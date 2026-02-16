# Student API

This is a simple REST API project for managing student records, built with Go and SQLite.

## Technologies Used

- **Language**: Go (Golang)
- **Database**: SQLite
- **Router**: net/http (Standard Library)
- **Configuration**: cleanenv
- **Validation**: go-playground/validator

## Installation

1.  **Clone the repository:**

    ```bash
    git clone https://github.com/Samir-Minddeft/student-api.git
    cd student-api
    ```

2.  **Download dependencies:**

    ```bash
    go mod download
    ```

## Configuration

Make sure you have a valid configuration file. By default, the application looks for a configuration file path provided via the `-config` flag.

Usually, you can use `config/local.yaml`.

## Usage

To run the server, execute the following command:

```bash
go run cmd/student-api/main.go -config config/local.yaml
```

The server will start on the configured port (default is usually `3000` or as specified in your config).

## API Endpoints

The API provides the following endpoints for managing students:

| Method     | Endpoint                   | Description                          |
| :--------- | :------------------------- | :----------------------------------- |
| **POST**   | `/api/student/create`      | Create a new student record          |
| **GET**    | `/api/student/{id}/get`    | Retrieve a student's details by ID   |
| **GET**    | `/api/student/list/get`    | Retrieve a list of all students      |
| **PATCH**  | `/api/student/{id}/update` | Update an existing student's details |
| **DELETE** | `/api/student/{id}/delete` | Delete a student record by ID        |

## Project Structure

- `cmd/student-api`: Main entry point of the application.
- `config`: Configuration files.
- `internal/http/handler`: HTTP request handlers.
- `internal/http/router`: API route definitions.
- `internal/storage`: Database interaction logic.
- `internal/types`: Data structures and types.
