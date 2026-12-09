# Sistema de Gestión de E-commerce en Go
Proyecto académico individual — Emilio Tinajero, Universidad Internacional del Ecuador (UIDE), Programación Orientada a Objetos 1.

## Ejecución
Desde la raíz del repositorio, con Go 1.22 o superior:

```bash
go run .
go test ./...
```

## Módulos y estructuras
- `productos`: `Producto` y `Catalogo`, registro, búsqueda, listado y actualización. `Registro` es la representación JSON.
- `inventario`: consulta, validación y modificación de stock; `ErrorStockInsuficiente` implementa `error`.
- `carrito`: `Carrito` e `Item`, selección de productos y cálculo de subtotales y total.
- `pedidos`: `Pedido`, validación, generación y registro de compras. Contiene un slice de `carrito.Item`.
- `main.go`: menú, entrada de datos, persistencia y la interfaz `Resumible`, implementada implícitamente por `Producto`, `Item` y `Pedido`.

## Aplicación académica
Unidad 1: funciones, condicionales, ciclos y switch. Unidad 2: arrays para el menú, slices, append, make, copy, len, range, structs, funciones constructoras y receptores por valor y por puntero. Unidad 3: campos no exportados, getters, setters con validación, errors.New, fmt.Errorf, errors.As, error personalizado e interfaces con polimorfismo. Los precios se almacenan como centavos enteros. El carrito es temporal; el catálogo y los pedidos se guardan en archivos JSON locales. Se conserva el precio capturado al agregar un producto al carrito.

## Alcance
Simulación por consola, sin dependencias externas, pagos, cuentas ni servicios web. Los archivos JSON se guardan por separado, no constituyen una transacción atómica frente a fallos de escritura. No editar los JSON mientras el programa está ejecutándose.

## Documentación
Consultar `docs/README.md` para el guion de comprobación. Material de las unidades 1, 2 y 3 de la asignatura y [documentación de Go](https://go.dev/doc/).
