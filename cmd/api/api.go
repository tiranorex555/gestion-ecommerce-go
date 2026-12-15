package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/tiranorex555/gestion-ecommerce-go/internal/carrito"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/inventario"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/pedidos"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/productos"
)

// API protege el estado compartido por las solicitudes HTTP concurrentes.
// El bloqueo abarca la validación, modificación y persistencia de cada operación.
type API struct {
	mu        sync.RWMutex
	catalogo  *productos.Catalogo
	carrito   *carrito.Carrito
	historial []pedidos.Pedido
	dir       string
}

type errorJSON struct {
	Error string `json:"error"`
}
type datosProducto struct {
	ID          int    `json:"id"`
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Precio      int    `json:"precio_centavos"`
	Stock       int    `json:"stock"`
}
type actualizacionProducto struct {
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Precio      int    `json:"precio_centavos"`
}
type datosStock struct {
	Stock *int `json:"stock"`
}
type datosItem struct {
	ProductoID int `json:"producto_id"`
	Cantidad   int `json:"cantidad"`
}

func nuevaAPI(dir string) (*API, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	a := &API{catalogo: productos.NewCatalogo(), carrito: carrito.NewCarrito(), historial: make([]pedidos.Pedido, 0), dir: dir}
	var registros []productos.Registro
	if err := leerJSON(filepath.Join(dir, "productos.json"), &registros); err != nil {
		return nil, err
	}
	for _, r := range registros {
		p, err := productos.NewProducto(r.ID, r.Nombre, r.Descripcion, r.Precio, r.Stock)
		if err != nil {
			return nil, err
		}
		if err := a.catalogo.RegistrarProducto(p); err != nil {
			return nil, err
		}
	}
	if err := leerJSON(filepath.Join(dir, "pedidos.json"), &a.historial); err != nil {
		return nil, err
	}
	if a.historial == nil {
		a.historial = make([]pedidos.Pedido, 0)
	}
	return a, nil
}

func leerJSON(ruta string, destino any) error {
	b, err := os.ReadFile(ruta)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, destino)
}

func responder(w http.ResponseWriter, estado int, dato any) {
	b, err := json.Marshal(dato)
	if err != nil {
		estado = http.StatusInternalServerError
		b = []byte(`{"error":"error de serializacion"}`)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	if _, err := w.Write(b); err != nil {
		log.Println("respuesta HTTP:", err)
	}
}
func fallo(w http.ResponseWriter, estado int, mensaje string) {
	responder(w, estado, errorJSON{mensaje})
}
func falloInterno(w http.ResponseWriter, err error) {
	log.Println("error interno:", err)
	fallo(w, http.StatusInternalServerError, "No se pudo completar la operación")
}
func recibir(w http.ResponseWriter, r *http.Request, destino any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(destino); err != nil {
		fallo(w, 400, "JSON inválido o campos incorrectos")
		return false
	}
	var extra any
	if err := d.Decode(&extra); err != io.EOF {
		fallo(w, 400, "Se esperaba un solo objeto JSON")
		return false
	}
	return true
}
func idRuta(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		fallo(w, 400, "ID inválido")
		return 0, false
	}
	return id, true
}

// Las rutas con método y parámetros requieren Go 1.22 o superior.
func (a *API) rutas() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /productos", a.listarProductos)
	m.HandleFunc("POST /productos", a.registrarProducto)
	m.HandleFunc("GET /productos/{id}", a.buscarProducto)
	m.HandleFunc("PUT /productos/{id}", a.actualizarProducto)
	m.HandleFunc("GET /inventario/{id}", a.consultarStock)
	m.HandleFunc("PUT /inventario/{id}", a.actualizarStock)
	m.HandleFunc("GET /carrito", a.verCarrito)
	m.HandleFunc("POST /carrito/items", a.agregarItem)
	m.HandleFunc("DELETE /carrito/items/{id}", a.eliminarItem)
	m.HandleFunc("GET /pedidos", a.listarPedidos)
	m.HandleFunc("POST /pedidos", a.confirmarPedido)
	return m
}

func registros(c *productos.Catalogo) []productos.Registro {
	r := make([]productos.Registro, 0)
	for _, p := range c.ListarProductos() {
		r = append(r, p.Registro())
	}
	return r
}
func copiarCatalogo(c *productos.Catalogo) (*productos.Catalogo, error) {
	nuevo := productos.NewCatalogo()
	for _, p := range c.ListarProductos() {
		if err := nuevo.RegistrarProducto(p); err != nil {
			return nil, err
		}
	}
	return nuevo, nil
}

// Primero se escribe un archivo temporal y luego se reemplaza el destino.
// Esto reduce el riesgo de dejar un JSON truncado ante errores de escritura.
func escribirArchivo(ruta string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(ruta), ".ecommerce-*.tmp")
	if err != nil {
		return err
	}
	nombre := f.Name()
	defer os.Remove(nombre)
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(nombre, ruta)
}
func (a *API) guardarCatalogo(c *productos.Catalogo) error {
	b, err := json.MarshalIndent(registros(c), "", "  ")
	if err != nil {
		return err
	}
	if err = escribirArchivo(filepath.Join(a.dir, "productos.json"), b); err != nil {
		return err
	}
	a.catalogo = c
	return nil
}
func (a *API) listarProductos(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	responder(w, 200, registros(a.catalogo))
}
func (a *API) registrarProducto(w http.ResponseWriter, r *http.Request) {
	var d datosProducto
	if !recibir(w, r, &d) {
		return
	}
	p, err := productos.NewProducto(d.ID, d.Nombre, d.Descripcion, d.Precio, d.Stock)
	if err != nil {
		fallo(w, 400, err.Error())
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err = a.catalogo.BuscarProducto(d.ID); err == nil {
		fallo(w, 409, "ID duplicado")
		return
	}
	c, err := copiarCatalogo(a.catalogo)
	if err != nil {
		falloInterno(w, err)
		return
	}
	if err = c.RegistrarProducto(p); err != nil {
		fallo(w, 400, err.Error())
		return
	}
	if err = a.guardarCatalogo(c); err != nil {
		falloInterno(w, err)
		return
	}
	w.Header().Set("Location", fmt.Sprintf("/productos/%d", p.ID()))
	responder(w, 201, p.Registro())
}
func (a *API) buscarProducto(w http.ResponseWriter, r *http.Request) {
	id, ok := idRuta(w, r)
	if !ok {
		return
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	p, err := a.catalogo.BuscarProducto(id)
	if err != nil {
		fallo(w, 404, err.Error())
		return
	}
	responder(w, 200, p.Registro())
}
func (a *API) actualizarProducto(w http.ResponseWriter, r *http.Request) {
	id, ok := idRuta(w, r)
	if !ok {
		return
	}
	var d actualizacionProducto
	if !recibir(w, r, &d) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, err := a.catalogo.BuscarProducto(id); err != nil {
		fallo(w, 404, err.Error())
		return
	}
	c, err := copiarCatalogo(a.catalogo)
	if err != nil {
		falloInterno(w, err)
		return
	}
	if err = c.ActualizarProducto(id, d.Nombre, d.Descripcion, d.Precio); err != nil {
		fallo(w, 400, err.Error())
		return
	}
	if err = a.guardarCatalogo(c); err != nil {
		falloInterno(w, err)
		return
	}
	p, _ := c.BuscarProducto(id)
	responder(w, 200, p.Registro())
}
func (a *API) consultarStock(w http.ResponseWriter, r *http.Request) {
	id, ok := idRuta(w, r)
	if !ok {
		return
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	p, err := a.catalogo.BuscarProducto(id)
	if err != nil {
		fallo(w, 404, err.Error())
		return
	}
	responder(w, 200, map[string]int{"producto_id": id, "stock": inventario.ConsultarStock(p)})
}
func (a *API) actualizarStock(w http.ResponseWriter, r *http.Request) {
	id, ok := idRuta(w, r)
	if !ok {
		return
	}
	var d datosStock
	if !recibir(w, r, &d) {
		return
	}
	if d.Stock == nil {
		fallo(w, 400, "Debe indicar el stock")
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	c, err := copiarCatalogo(a.catalogo)
	if err != nil {
		falloInterno(w, err)
		return
	}
	p, err := c.BuscarProducto(id)
	if err != nil {
		fallo(w, 404, err.Error())
		return
	}
	if err = inventario.ActualizarStock(p, *d.Stock); err != nil {
		fallo(w, 400, err.Error())
		return
	}
	if err = a.guardarCatalogo(c); err != nil {
		falloInterno(w, err)
		return
	}
	responder(w, 200, map[string]int{"producto_id": id, "stock": p.Stock()})
}
func (a *API) resumenCarrito() any {
	return struct {
		Items []carrito.Item `json:"items"`
		Total int64          `json:"total_centavos"`
	}{a.carrito.Items(), a.carrito.CalcularTotal()}
}
func (a *API) verCarrito(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	responder(w, 200, a.resumenCarrito())
}
func (a *API) agregarItem(w http.ResponseWriter, r *http.Request) {
	var d datosItem
	if !recibir(w, r, &d) {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	p, err := a.catalogo.BuscarProducto(d.ProductoID)
	if err != nil {
		fallo(w, 404, err.Error())
		return
	}
	if err = a.carrito.AgregarAlCarrito(p, d.Cantidad); err != nil {
		var stock inventario.ErrorStockInsuficiente
		if errors.As(err, &stock) {
			fallo(w, 409, err.Error())
		} else {
			fallo(w, 400, err.Error())
		}
		return
	}
	responder(w, 201, a.resumenCarrito())
}
func (a *API) eliminarItem(w http.ResponseWriter, r *http.Request) {
	id, ok := idRuta(w, r)
	if !ok {
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if err := a.carrito.EliminarDelCarrito(id); err != nil {
		fallo(w, 404, err.Error())
		return
	}
	responder(w, 200, a.resumenCarrito())
}
func (a *API) listarPedidos(w http.ResponseWriter, r *http.Request) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	responder(w, 200, a.historial)
}

// Las dos representaciones JSON son independientes. Las goroutines las preparan
// concurrentemente; el canal entrega los resultados y WaitGroup coordina su cierre.
// No se escribe ningún archivo hasta comprobar ambos resultados.
type resultadoJSON struct {
	nombre string
	datos  []byte
	err    error
}

func serializar(nombre string, dato any, salida chan<- resultadoJSON) {
	b, err := json.MarshalIndent(dato, "", "  ")
	salida <- resultadoJSON{nombre, b, err}
}
func prepararPedido(c *productos.Catalogo, h []pedidos.Pedido) (map[string][]byte, error) {
	ch := make(chan resultadoJSON, 2)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); serializar("productos.json", registros(c), ch) }()
	go func() { defer wg.Done(); serializar("pedidos.json", h, ch) }()
	go func() { wg.Wait(); close(ch) }()
	archivos := make(map[string][]byte, 2)
	var primerError error
	for r := range ch {
		if r.err != nil {
			primerError = r.err
		} else {
			archivos[r.nombre] = r.datos
		}
	}
	return archivos, primerError
}
func (a *API) confirmarPedido(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	c, err := copiarCatalogo(a.catalogo)
	if err != nil {
		falloInterno(w, err)
		return
	}
	id := 1
	for _, p := range a.historial {
		if p.ID >= id {
			id = p.ID + 1
		}
	}
	p, err := pedidos.GenerarPedido(id, a.carrito, c)
	if err != nil {
		fallo(w, 409, err.Error())
		return
	}
	h := append([]pedidos.Pedido{}, a.historial...)
	h = pedidos.RegistrarPedido(h, p)
	archivos, err := prepararPedido(c, h)
	if err != nil {
		falloInterno(w, err)
		return
	}
	rutaProductos := filepath.Join(a.dir, "productos.json")
	anterior, err := json.MarshalIndent(registros(a.catalogo), "", "  ")
	if err != nil {
		falloInterno(w, err)
		return
	}
	if err = escribirArchivo(rutaProductos, archivos["productos.json"]); err != nil {
		falloInterno(w, err)
		return
	}
	if err = escribirArchivo(filepath.Join(a.dir, "pedidos.json"), archivos["pedidos.json"]); err != nil {
		// Compensación ante un error de escritura; no sustituye una transacción de BD.
		if restaurar := escribirArchivo(rutaProductos, anterior); restaurar != nil {
			log.Println("No se pudo restaurar el inventario:", restaurar)
		}
		falloInterno(w, err)
		return
	}
	a.catalogo = c
	a.historial = h
	a.carrito.Vaciar()
	responder(w, 201, p)
}
