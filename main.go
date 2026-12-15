package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/carrito"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/inventario"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/pedidos"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/productos"
	"os"
	"strconv"
	"strings"
)

// Resumible permite mostrar entidades diferentes a través de un contrato común.
type Resumible interface{ Resumen() string }

func mostrar(r Resumible) { fmt.Println(r.Resumen()) }

var lector = bufio.NewScanner(os.Stdin)

func leer(mensaje string) string {
	fmt.Print(mensaje)
	if !lector.Scan() {
		fmt.Println("\nFin de entrada")
		os.Exit(0)
	}
	return strings.TrimSpace(lector.Text())
}
func entero(mensaje string) (int, error) {
	n, err := strconv.Atoi(leer(mensaje))
	if err != nil {
		return 0, errors.New("ingrese un número entero válido")
	}
	return n, nil
}

// Convierte dólares escritos con hasta dos decimales a centavos sin usar flotantes.
func dinero(mensaje string) (int, error) {
	s := strings.ReplaceAll(leer(mensaje), ",", ".")
	partes := strings.Split(s, ".")
	if len(partes) > 2 || partes[0] == "" {
		return 0, errors.New("precio inválido")
	}
	d, e := strconv.Atoi(partes[0])
	if e != nil || d < 0 || d > 1000000 || strings.HasPrefix(s, "-") {
		return 0, errors.New("precio inválido")
	}
	c := 0
	if len(partes) == 2 {
		v := partes[1]
		if len(v) == 1 {
			v += "0"
		}
		if len(v) != 2 || v[0] < '0' || v[0] > '9' || v[1] < '0' || v[1] > '9' {
			return 0, errors.New("use hasta dos decimales")
		}
		c, _ = strconv.Atoi(v)
	}
	return d*100 + c, nil
}
func cargar(ruta string, destino any) error {
	b, e := os.ReadFile(ruta)
	if errors.Is(e, os.ErrNotExist) {
		return nil
	}
	if e != nil {
		return e
	}
	return json.Unmarshal(b, destino)
}
func guardar(ruta string, dato any) error {
	b, e := json.MarshalIndent(dato, "", "  ")
	if e != nil {
		return e
	}
	return os.WriteFile(ruta, b, 0644)
}
func guardarCatalogo(c *productos.Catalogo) error {
	r := make([]productos.Registro, 0)
	for _, p := range c.ListarProductos() {
		r = append(r, p.Registro())
	}
	return guardar("datos/productos.json", r)
}
func menu(opciones []string) {
	for i, o := range opciones {
		fmt.Printf("%d. %s\n", i+1, o)
	}
	fmt.Println("0. 🚪 Volver / Salir")
}
func seleccionar(c *productos.Catalogo) (*productos.Producto, error) {
	id, e := entero("ID: ")
	if e != nil {
		return nil, e
	}
	return c.BuscarProducto(id)
}
func productosMenu(c *productos.Catalogo) error {
	menu([]string{"Registrar producto", "Listar productos", "Buscar producto", "Actualizar producto"})
	switch leer("🦖 Selecciona una opción: ") {
	case "0":
		return nil
	case "1":
		id, e := entero("ID: ")
		if e != nil {
			return e
		}
		n := leer("Nombre: ")
		d := leer("Descripción: ")
		p, e := dinero("Precio en USD: ")
		if e != nil {
			return e
		}
		s, e := entero("Stock: ")
		if e != nil {
			return e
		}
		obj, e := productos.NewProducto(id, n, d, p, s)
		if e != nil {
			return e
		}
		if e = c.RegistrarProducto(obj); e != nil {
			return e
		}
		return guardarCatalogo(c)
	case "2":
		for _, p := range c.ListarProductos() {
			mostrar(p)
		}
		if len(c.ListarProductos()) == 0 {
			fmt.Println("📦 Catálogo vacío")
		}
	case "3":
		p, e := seleccionar(c)
		if e != nil {
			return e
		}
		mostrar(p)
	case "4":
		p, e := seleccionar(c)
		if e != nil {
			return e
		}
		n := leer("Nuevo nombre: ")
		d := leer("Nueva descripción: ")
		v, e := dinero("Nuevo precio: ")
		if e != nil {
			return e
		}
		if e = c.ActualizarProducto(p.ID(), n, d, v); e != nil {
			return e
		}
		return guardarCatalogo(c)
	default:
		return errors.New("opción inválida")
	}
	return nil
}
func inventarioMenu(c *productos.Catalogo) error {
	menu([]string{"Consultar stock", "Actualizar stock"})
	o := leer("🦖 Selecciona una opción: ")
	if o == "0" {
		return nil
	}
	if o != "1" && o != "2" {
		return errors.New("opción inválida")
	}
	p, e := seleccionar(c)
	if e != nil {
		return e
	}
	if o == "1" {
		fmt.Println("Existencias:", inventario.ConsultarStock(p))
		return nil
	}
	s, e := entero("Nuevo stock: ")
	if e != nil {
		return e
	}
	if e = inventario.ActualizarStock(p, s); e != nil {
		return e
	}
	return guardarCatalogo(c)
}
func verCarrito(c *carrito.Carrito) {
	for _, i := range c.Items() {
		mostrar(i)
	}
	fmt.Printf("💰 Total: $%.2f\n", float64(c.CalcularTotal())/100)
}
func carritoMenu(c *productos.Catalogo, k *carrito.Carrito) error {
	menu([]string{"Agregar producto", "Eliminar producto", "Modificar cantidad", "Ver carrito"})
	o := leer("🦖 Selecciona una opción: ")
	switch o {
	case "0":
		return nil
	case "1", "3":
		p, e := seleccionar(c)
		if e != nil {
			return e
		}
		n, e := entero("Cantidad: ")
		if e != nil {
			return e
		}
		if o == "1" {
			return k.AgregarAlCarrito(p, n)
		}
		return k.ModificarCantidad(p, n)
	case "2":
		id, e := entero("ID: ")
		if e != nil {
			return e
		}
		return k.EliminarDelCarrito(id)
	case "4":
		verCarrito(k)
		return nil
	default:
		return errors.New("opción inválida")
	}
}
func pedidosMenu(c *productos.Catalogo, k *carrito.Carrito, h *[]pedidos.Pedido) error {
	menu([]string{"Confirmar compra", "Historial de pedidos"})
	switch leer("🦖 Selecciona una opción: ") {
	case "0":
		return nil
	case "1":
		verCarrito(k)
		if leer("Confirmar (s/n): ") != "s" {
			return nil
		}
		id := 1
		for _, p := range *h {
			if p.ID >= id {
				id = p.ID + 1
			}
		}
		p, e := pedidos.GenerarPedido(id, k, c)
		if e != nil {
			return e
		}
		*h = pedidos.RegistrarPedido(*h, p)
		if e = guardarCatalogo(c); e != nil {
			return fmt.Errorf("no se guardó inventario: %w", e)
		}
		if e = guardar("datos/pedidos.json", *h); e != nil {
			return fmt.Errorf("no se guardó pedido: %w", e)
		}
		k.Vaciar()
		mostrar(p)
		return nil
	case "2":
		for _, p := range *h {
			mostrar(p)
			for _, i := range p.Items {
				mostrar(i)
			}
		}
		if len(*h) == 0 {
			fmt.Println("📋 Sin pedidos")
		}
		return nil
	default:
		return errors.New("opción inválida")
	}
}
func main() {
	if e := os.MkdirAll("datos", 0755); e != nil {
		fmt.Println(e)
		return
	}
	c := productos.NewCatalogo()
	k := carrito.NewCarrito()
	h := make([]pedidos.Pedido, 0)
	var registros []productos.Registro
	if e := cargar("datos/productos.json", &registros); e != nil {
		fmt.Println("Error cargando productos:", e)
		return
	}
	for _, r := range registros {
		p, e := productos.NewProducto(r.ID, r.Nombre, r.Descripcion, r.Precio, r.Stock)
		if e == nil {
			e = c.RegistrarProducto(p)
		}
		if e != nil {
			fmt.Println("Datos inválidos:", e)
			return
		}
	}
	if e := cargar("datos/pedidos.json", &h); e != nil {
		fmt.Println("Error cargando pedidos:", e)
		return
	}
	opciones := [...]string{"📦 Gestión de productos", "🏬 Gestión de inventario", "🛒 Carrito de compras", "📋 Gestión de pedidos"}
	for {
		fmt.Println("\n══════════ 🦖 NEXCODE COMMERCE ══════════")
		menu(opciones[:])
		var e error
		switch leer("🦖 Selecciona una opción: ") {
		case "0":
			return
		case "1":
			e = productosMenu(c)
		case "2":
			e = inventarioMenu(c)
		case "3":
			e = carritoMenu(c, k)
		case "4":
			e = pedidosMenu(c, k, &h)
		default:
			e = errors.New("opción inválida")
		}
		if e != nil {
			var stock inventario.ErrorStockInsuficiente
			if errors.As(e, &stock) {
				fmt.Printf("⚠️ Error de inventario: %s\n", stock.Error())
			} else {
				fmt.Println("❌ Error:", e)
			}
		}
	}
}
