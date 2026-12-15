package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func solicitud(h http.Handler, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func comprobar(t *testing.T, h http.Handler, metodo, ruta, cuerpo string, estado int) *httptest.ResponseRecorder {
	t.Helper()
	w := solicitud(h, metodo, ruta, cuerpo)
	if w.Code != estado {
		t.Fatalf("%s %s: esperado %d, recibido %d: %s", metodo, ruta, estado, w.Code, w.Body.String())
	}
	if !json.Valid(w.Body.Bytes()) {
		t.Fatalf("Respuesta no es JSON: %s", w.Body.String())
	}
	return w
}

const productoPrueba = `{"id":1,"nombre":"Teclado","descripcion":"Prueba","precio_centavos":2550,"stock":10}`

func TestServiciosREST(t *testing.T) {
	dir := t.TempDir()
	a, err := nuevaAPI(dir)
	if err != nil {
		t.Fatal(err)
	}
	h := a.rutas()
	casos := []struct {
		nombre, metodo, ruta, cuerpo string
		estado                       int
	}{
		{"Listar productos", "GET", "/productos", "", 200},
		{"Registrar producto", "POST", "/productos", productoPrueba, 201},
		{"Buscar producto", "GET", "/productos/1", "", 200},
		{"Actualizar producto", "PUT", "/productos/1", `{"nombre":"Teclado USB","descripcion":"Prueba","precio_centavos":2550}`, 200},
		{"Consultar stock", "GET", "/inventario/1", "", 200},
		{"Actualizar stock", "PUT", "/inventario/1", `{"stock":10}`, 200},
		{"Agregar artículo", "POST", "/carrito/items", `{"producto_id":1,"cantidad":2}`, 201},
		{"Consultar carrito", "GET", "/carrito", "", 200},
		{"Eliminar artículo", "DELETE", "/carrito/items/1", "", 200},
		{"Agregar para compra", "POST", "/carrito/items", `{"producto_id":1,"cantidad":2}`, 201},
		{"Confirmar pedido", "POST", "/pedidos", "", 201},
		{"Listar pedidos", "GET", "/pedidos", "", 200},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			w := comprobar(t, h, c.metodo, c.ruta, c.cuerpo, c.estado)
			if c.nombre == "Confirmar pedido" {
				var p struct {
					Total int64 `json:"total_centavos"`
				}
				if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil || p.Total != 5100 {
					t.Fatalf("Total incorrecto: %s", w.Body.String())
				}
			}
		})
	}
	t.Run("Persistencia", func(t *testing.T) {
		b, err := nuevaAPI(dir)
		if err != nil {
			t.Fatal(err)
		}
		w := comprobar(t, b.rutas(), "GET", "/inventario/1", "", 200)
		var s map[string]int
		if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil || s["stock"] != 8 {
			t.Fatalf("Stock incorrecto: %s", w.Body.String())
		}
		if len(b.historial) != 1 {
			t.Fatal("Pedido no persistido")
		}
	})
}
func TestValidaciones(t *testing.T) {
	a, err := nuevaAPI(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := a.rutas()
	comprobar(t, h, "POST", "/productos", productoPrueba, 201)
	comprobar(t, h, "POST", "/productos", productoPrueba, 409)
	comprobar(t, h, "POST", "/productos", `{`, 400)
	comprobar(t, h, "POST", "/productos", `{"id":2,"nombre":"X","precio_centavos":0,"stock":1}`, 400)
	comprobar(t, h, "GET", "/productos/999", "", 404)
	comprobar(t, h, "PUT", "/inventario/1", `{"stock":-1}`, 400)
	comprobar(t, h, "POST", "/carrito/items", `{"producto_id":1,"cantidad":15}`, 409)
	comprobar(t, h, "POST", "/pedidos", "", 409)
}
func TestConcurrencia(t *testing.T) {
	a, err := nuevaAPI(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := a.rutas()
	comprobar(t, h, "POST", "/productos", productoPrueba, 201)
	// Veinte solicitudes intentan agregar una unidad a un carrito con stock diez.
	// El canal recibe los resultados; el bloqueo protege el stock y la selección.
	resultados := make(chan int, 20)
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resultados <- solicitud(h, "POST", "/carrito/items", `{"producto_id":1,"cantidad":1}`).Code
		}()
	}
	wg.Wait()
	close(resultados)
	aceptadas, rechazadas := 0, 0
	for c := range resultados {
		switch c {
		case 201:
			aceptadas++
		case 409:
			rechazadas++
		default:
			t.Fatalf("Código inesperado %d", c)
		}
	}
	if aceptadas != 10 || rechazadas != 10 {
		t.Fatalf("aceptadas %d, rechazadas %d", aceptadas, rechazadas)
	}
	comprobar(t, h, "POST", "/pedidos", "", 201)
	w := comprobar(t, h, "GET", "/inventario/1", "", 200)
	var s map[string]int
	if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil || s["stock"] != 0 {
		t.Fatalf("Stock incorrecto: %s", w.Body.String())
	}
	t.Logf("20 solicitudes simultáneas: %d aceptadas, %d rechazadas; stock final 0", aceptadas, rechazadas)
}
