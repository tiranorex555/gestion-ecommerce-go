// Package pedidos valida y registra las compras confirmadas.
package pedidos

import (
	"errors"
	"fmt"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/carrito"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/inventario"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/productos"
	"time"
)

type Pedido struct {
	ID    int            `json:"id"`
	Fecha time.Time      `json:"fecha"`
	Items []carrito.Item `json:"items"`
	Total int64          `json:"total_centavos"`
}

func (p Pedido) Resumen() string {
	return fmt.Sprintf("Pedido %d | %s | %d artículos distintos | Total $%.2f", p.ID, p.Fecha.Format("2006-01-02 15:04"), len(p.Items), float64(p.Total)/100)
}
func ValidarPedido(c *carrito.Carrito, catalogo *productos.Catalogo) error {
	if len(c.Items()) == 0 {
		return errors.New("el carrito está vacío")
	}
	for _, item := range c.Items() {
		p, err := catalogo.BuscarProducto(item.ProductoID)
		if err != nil {
			return err
		}
		if err = inventario.ValidarStock(p, item.Cantidad); err != nil {
			return err
		}
	}
	return nil
}

// GenerarPedido valida todas las existencias antes de descontar ninguna.
// El precio guardado en el carrito se conserva al confirmar la compra.
func GenerarPedido(id int, c *carrito.Carrito, catalogo *productos.Catalogo) (Pedido, error) {
	if err := ValidarPedido(c, catalogo); err != nil {
		return Pedido{}, err
	}
	pedido := Pedido{id, time.Now(), c.Items(), c.CalcularTotal()}
	for _, item := range pedido.Items {
		p, err := catalogo.BuscarProducto(item.ProductoID)
		if err != nil {
			return Pedido{}, err
		}
		if err = inventario.ActualizarStock(p, p.Stock()-item.Cantidad); err != nil {
			return Pedido{}, err
		}
	}
	return pedido, nil
}
func RegistrarPedido(historial []Pedido, p Pedido) []Pedido { return append(historial, p) }
