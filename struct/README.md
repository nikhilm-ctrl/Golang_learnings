# Simple Struct API - Usage Examples

## How to Run the Main Examples

From the `struct` folder:
```bash
go run main.go
```

This will show:
1. **Struct Patterns** - Various struct patterns (embedding, composition, nested, etc.)
2. **Marshaling Examples** - Converting structs to JSON
3. **Unmarshaling Examples** - Converting JSON to structs
4. **Custom Marshaling** - Advanced JSON handling
5. **Combined Examples** - Full round-trip examples

## How to Run the REST API

From the `api` folder:
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints with Examples

### Create User (POST)
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "age": 30
  }'
```

### Get All Users (GET)
```bash
curl http://localhost:8080/users
```

### Get Specific User (GET)
```bash
curl http://localhost:8080/users?id=1
```

### Create Product (POST)
```bash
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Laptop",
    "price": 999.99,
    "category": "Electronics",
    "in_stock": true
  }'
```

### Get All Products (GET)
```bash
curl http://localhost:8080/products
```

### Health Check (GET)
```bash
curl http://localhost:8080/health
```

## File Structure

```
struct/
├── main.go                 # Original struct examples
├── patterns.go             # Various struct patterns
├── marshaling.go           # JSON marshaling/unmarshaling examples
└── api/
    ├── go.mod
    ├── main.go            # REST API server
    └── models/
        ├── user.go        # User struct definitions
        └── product.go     # Product struct definitions
```

## Key Concepts Demonstrated

### 1. Struct Patterns
- Basic structs
- Embedded structs (composition)
- Field promotion
- Multiple embedding
- Nested anonymous structs
- Pointers in structs
- Maps in structs
- Interface-based patterns

### 2. JSON Marshaling
- Basic marshal
- Pretty print with indentation
- Marshal slices
- Marshal nested structs
- Custom response wrappers

### 3. JSON Unmarshaling
- Basic unmarshal
- Unmarshal slices
- Unmarshal nested structures
- Error handling
- Type validation

### 4. REST API
- POST request handling
- Request body unmarshaling
- Response marshaling
- Error handling
- HTTP status codes
- JSON content type headers
