package pedidos

import (
	"github.com/tiranorex555/gestion-ecommerce-go/internal/carrito"
	"github.com/tiranorex555/gestion-ecommerce-go/internal/productos"
	"testing"
)

func TestCompra(t *testing.T) {
	c := productos.NewCatalogo()
	p, e := productos.NewProducto(1, "Teclado", "USB", 2550, 10)
	if e != nil {
		t.Fatal(e)
	}
	if e = c.RegistrarProducto(p); e != nil {
		t.Fatal(e)
	}
	if e = c.RegistrarProducto(p); e == nil {
		t.Fatal("aceptó duplicado")
	}
	k := carrito.NewCarrito()
	if _, e = GenerarPedido(1, k, c); e == nil {
		t.Fatal("aceptó carrito vacío")
	}
	ref, _ := c.BuscarProducto(1)
	if e = k.AgregarAlCarrito(ref, 11); e == nil {
		t.Fatal("aceptó exceso de stock")
	}
	if e = k.AgregarAlCarrito(ref, 2); e != nil {
		t.Fatal(e)
	}
	pedido, e := GenerarPedido(1, k, c)
	if e != nil {
		t.Fatal(e)
	}
	if pedido.Total != 5100 || ref.Stock() != 8 {
		t.Fatalf("total o stock incorrectos: %d, %d", pedido.Total, ref.Stock())
	}
}
