// Package inventario controla las existencias de los productos.
package inventario

import (
	"errors"
	"fmt"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/productos"
)

type ErrorStockInsuficiente struct{ Disponible, Solicitado int }

func (e ErrorStockInsuficiente) Error() string {
	return fmt.Sprintf("stock insuficiente: disponible %d, solicitado %d", e.Disponible, e.Solicitado)
}
func ConsultarStock(p *productos.Producto) int { return p.Stock() }
func ValidarStock(p *productos.Producto, cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad debe ser positiva")
	}
	if cantidad > p.Stock() {
		return ErrorStockInsuficiente{p.Stock(), cantidad}
	}
	return nil
}
func ActualizarStock(p *productos.Producto, cantidad int) error { return p.SetStock(cantidad) }
