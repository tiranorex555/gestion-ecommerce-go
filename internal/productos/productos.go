// Package productos administra el catálogo y protege los datos de cada producto.
package productos

import (
	"errors"
	"fmt"
	"strings"
)

type Producto struct {
	id                  int
	nombre, descripcion string
	precio, stock       int
}

// Registro es la representación pública utilizada para guardar datos en JSON.
// El precio se almacena en centavos para evitar errores de redondeo.
type Registro struct {
	ID          int    `json:"id"`
	Nombre      string `json:"nombre"`
	Descripcion string `json:"descripcion"`
	Precio      int    `json:"precio_centavos"`
	Stock       int    `json:"stock"`
}

func NewProducto(id int, nombre, descripcion string, precio, stock int) (Producto, error) {
	if id <= 0 {
		return Producto{}, errors.New("el ID debe ser positivo")
	}
	p := Producto{id: id}
	if err := p.SetDatos(nombre, descripcion, precio); err != nil {
		return Producto{}, err
	}
	if err := p.SetStock(stock); err != nil {
		return Producto{}, err
	}
	return p, nil
}

func (p Producto) ID() int        { return p.id }
func (p Producto) Nombre() string { return p.nombre }
func (p Producto) Precio() int    { return p.precio }
func (p Producto) Stock() int     { return p.stock }
func (p Producto) Registro() Registro {
	return Registro{p.id, p.nombre, p.descripcion, p.precio, p.stock}
}
func (p Producto) Resumen() string {
	return fmt.Sprintf("ID %d | %s | %s | $%.2f | Stock: %d", p.id, p.nombre, p.descripcion, float64(p.precio)/100, p.stock)
}

func (p *Producto) SetDatos(nombre, descripcion string, precio int) error {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return errors.New("el nombre no puede estar vacío")
	}
	if precio <= 0 || precio > 100000000 {
		return errors.New("precio fuera del rango permitido")
	}
	p.nombre, p.descripcion, p.precio = nombre, descripcion, precio
	return nil
}
func (p *Producto) SetStock(stock int) error {
	if stock < 0 || stock > 1000000 {
		return errors.New("stock fuera del rango permitido")
	}
	p.stock = stock
	return nil
}

type Catalogo struct{ productos []Producto }

func NewCatalogo() *Catalogo { return &Catalogo{productos: make([]Producto, 0)} }
func (c *Catalogo) BuscarProducto(id int) (*Producto, error) {
	for i := range c.productos {
		if c.productos[i].ID() == id {
			return &c.productos[i], nil
		}
	}
	return nil, fmt.Errorf("producto %d no encontrado", id)
}
func (c *Catalogo) RegistrarProducto(p Producto) error {
	if p.ID() <= 0 || p.Precio() <= 0 || p.Nombre() == "" {
		return errors.New("producto inválido")
	}
	if _, err := c.BuscarProducto(p.ID()); err == nil {
		return errors.New("ID duplicado")
	}
	c.productos = append(c.productos, p)
	return nil
}
func (c *Catalogo) ListarProductos() []Producto {
	resultado := make([]Producto, len(c.productos))
	copy(resultado, c.productos)
	return resultado
}
func (c *Catalogo) ActualizarProducto(id int, nombre, descripcion string, precio int) error {
	p, err := c.BuscarProducto(id)
	if err != nil {
		return err
	}
	return p.SetDatos(nombre, descripcion, precio)
}
