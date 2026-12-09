// Package carrito administra la selección de productos y los cálculos de compra.
package carrito

import (
	"errors"
	"fmt"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/inventario"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/productos"
)

type Item struct {
	ProductoID int    `json:"producto_id"`
	Nombre     string `json:"nombre"`
	Precio     int    `json:"precio_centavos"`
	Cantidad   int    `json:"cantidad"`
}

func CalcularSubtotal(precio, cantidad int) int64 { return int64(precio) * int64(cantidad) }
func (i Item) Subtotal() int64                    { return CalcularSubtotal(i.Precio, i.Cantidad) }
func (i Item) Resumen() string {
	return fmt.Sprintf("ID %d | %s x%d | $%.2f", i.ProductoID, i.Nombre, i.Cantidad, float64(i.Subtotal())/100)
}

type Carrito struct{ items []Item }

func NewCarrito() *Carrito       { return &Carrito{items: make([]Item, 0)} }
func (c *Carrito) Items() []Item { r := make([]Item, len(c.items)); copy(r, c.items); return r }
func (c *Carrito) AgregarAlCarrito(p *productos.Producto, cantidad int) error {
	if err := inventario.ValidarStock(p, cantidad); err != nil {
		return err
	}
	for _, item := range c.items {
		if item.ProductoID == p.ID() {
			return c.ModificarCantidad(p, item.Cantidad+cantidad)
		}
	}
	c.items = append(c.items, Item{p.ID(), p.Nombre(), p.Precio(), cantidad})
	return nil
}
func (c *Carrito) ModificarCantidad(p *productos.Producto, cantidad int) error {
	if err := inventario.ValidarStock(p, cantidad); err != nil {
		return err
	}
	for i := range c.items {
		if c.items[i].ProductoID == p.ID() {
			c.items[i].Cantidad = cantidad
			return nil
		}
	}
	return errors.New("producto no está en el carrito")
}
func (c *Carrito) EliminarDelCarrito(id int) error {
	for i, item := range c.items {
		if item.ProductoID == id {
			c.items = append(c.items[:i], c.items[i+1:]...)
			return nil
		}
	}
	return errors.New("producto no está en el carrito")
}
func (c *Carrito) CalcularTotal() int64 {
	var total int64
	for _, item := range c.items {
		total += item.Subtotal()
	}
	return total
}
func (c *Carrito) Vaciar() { c.items = nil }
