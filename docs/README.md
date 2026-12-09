# Comprobación del sistema
1. Ejecutar `go test ./...` y `go run .` desde la raíz.
2. Productos: registrar ID 1, Teclado, USB, precio 25.50, stock 10.
3. Listar y consultar producto. Probar un ID duplicado o un precio negativo.
4. Carrito: intentar agregar 11 unidades; debe fallar. Agregar 2 unidades; el total debe ser $51.00.
5. Pedidos: confirmar con s. Consultar el inventario; deben quedar 8 unidades.
6. Salir y volver a ejecutar. Consultar historial y catálogo; deben conservarse.

## Video explicativo
Mostrar los cuatro paquetes, Producto y sus campos privados, NewProducto, SetDatos y SetStock, los slices, ErrorStockInsuficiente, Resumible y la función mostrar. Explicar que Go satisface interfaces implícitamente.

## Video demostrativo
Realizar la secuencia de comprobación anterior y mostrar los archivos JSON.
