package main

import (
	"fmt"
	"net"
	"strings"
)

func main(){
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}
	defer listener.Close()
	fmt.Println("Server berjalan di :8080")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error : ", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn){
	defer conn.Close()

	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil{
		return
	}

	raw := string(buf[:n])
	fmt.Println("Request Mentah")
	fmt.Println(raw)

	lines := strings.Split(raw, "\r\n")
	parts := strings.Fields(lines[0])
	if len(parts) < 2{
		return
	}

	method := parts[0]
	path := parts[1]

	route(conn, method, path, raw)
}

func route(conn net.Conn, method, path, rawRequst string){
	switch{
	case method == "GET" && path == "/" :
		serveHTML(conn)
	case method == "GET" && path == "/api/hello" :
		serveJSON(conn)
	default:
		serve404(conn)
	}
}

func serveHTML(conn net.Conn){
	body := `<!DOCTYPE html>
<html>
<head><title>Server Go Saya</title></head>
<body>
  <h1>Halo dari raw HTTP server!</h1>
  <p>Dibangun tanpa framework apapun.</p>
  <a href="/api/hello">Lihat JSON →</a>
</body>
</html>`

	response := "HTTP/1.1 200 OK\r\n" +
        "Content-Type: text/html; charset=utf-8\r\n" +
        fmt.Sprintf("Content-Length: %d\r\n", len(body)) +
        "Connection: close\r\n" +
        "\r\n" +  // <-- baris kosong wajib ada, pemisah header & body
        body

	conn.Write([]byte(response))
}

func serveJSON(conn net.Conn){
	body := `{"status":"ok","message":"Halo dari Go!","framework":null}`

    response := "HTTP/1.1 200 OK\r\n" +
        "Content-Type: application/json\r\n" +
        fmt.Sprintf("Content-Length: %d\r\n", len(body)) +
        "Connection: close\r\n" +
        "\r\n" +
        body

    conn.Write([]byte(response))
}

func serve404(conn net.Conn){
	body := "404 - Halaman tidak ditemukan"
    response := "HTTP/1.1 404 Not Found\r\n" +
        "Content-Type: text/plain\r\n" +
        fmt.Sprintf("Content-Length: %d\r\n", len(body)) +
        "\r\n" +
        body
    conn.Write([]byte(response))
}