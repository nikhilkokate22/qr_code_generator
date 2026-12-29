# QR Code Generator

A lightweight backend application developed using **Golang (Go) and Gin Framework** that generates QR codes from personal information and converts them into PDF documents. The generated PDF is then packaged into a ZIP archive and provided as a downloadable file through a REST API.

## 🚀 Features

- Generate QR codes using personal information.
- Accept Name, Email, and Phone through JSON requests.
- Encode personal information into a QR code.
- Generate QR codes in PNG format.
- Embed QR codes into an A4 PDF document.
- Automatically compress the generated PDF into a ZIP archive.
- Download the generated ZIP file through a REST API.
- Modular architecture with separate controller, service, DTO, routes, and utility packages.

## 🛠️ Technologies Used

| Technology | Purpose |
|---|---|
| Go (Golang) | Backend programming language |
| Gin | REST API framework |
| go-qrcode | QR code generation |
| gofpdf | PDF document generation |
| archive/zip | ZIP file creation |

## 📁 Project Structure

```text
qr_code_generator/
│
├── app/
│   └── app.go
│
├── controller/
│   └── qr_controller.go
│
├── dto/
│   └── person_request.go
│
├── routes/
│   └── routes.go
│
├── service/
│   └── qr_service.go
│
├── utils/
│   ├── qr_generator.go
│   └── zip_generator.go
│
├── main.go
├── go.mod
├── go.sum
└── README.md
```

## ⚙️ Installation and Setup

### 1. Clone the Repository

```bash
git clone https://github.com/nikhilkokate22/qr_code_generator.git
```

### 2. Navigate to the Project Directory

```bash
cd qr_code_generator
```

### 3. Install Dependencies

```bash
go mod tidy
```

### 4. Run the Application

```bash
go run main.go
```

The application starts on:

```text
http://localhost:8080
```

## 📡 API Documentation

### Generate QR Code

Generates a QR code containing the provided personal information, creates a PDF document, and returns it inside a ZIP archive.

**Endpoint:**

```http
POST /api/generate-qr
```

**Request Headers:**

```http
Content-Type: application/json
```

**Request Body:**

```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "phone": "9876543210"
}
```

**Successful Response:**

```http
HTTP/1.1 200 OK
Content-Type: application/zip
Content-Disposition: attachment; filename=qr_files.zip
```

**Downloaded File:**

```text
qr_files.zip
    └── qr_code.pdf
```

The PDF contains the generated QR code, which encodes the provided Name, Email, and Phone information.

**Error Responses:**

| Status Code | Description |
|---|---|
| 400 Bad Request | Invalid JSON request |
| 500 Internal Server Error | QR code, PDF, or ZIP generation failure |

## 🔄 Application Workflow

1. Client sends a POST request with personal information in JSON format.
2. Gin controller receives and binds the JSON request.
3. Service layer combines Name, Email, and Phone into a single string.
4. QR code is generated using the `go-qrcode` library.
5. Generated QR code is embedded into an A4 PDF using `gofpdf`.
6. PDF document is compressed into a ZIP archive using Go's `archive/zip` package.
7. API returns the ZIP archive as a downloadable response.

## 🧩 Project Architecture

The application follows a modular layered architecture:

- **App:** Holds application-level dependencies.
- **Controller:** Handles HTTP requests, JSON binding, and API responses.
- **DTO:** Defines the structure of incoming request data.
- **Routes:** Registers API endpoints.
- **Service:** Handles the business logic and coordinates QR, PDF, and ZIP generation.
- **Utils:** Contains reusable utility functions for QR code generation, PDF creation, and ZIP compression.

## 👨‍💻 Author

**Nikhil Kokate**

GitHub: [@nikhilkokate22](https://github.com/nikhilkokate22)

---

If you find this project useful, don't forget to ⭐ the repository!
