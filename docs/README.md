# Documentación académica

Esta carpeta se utiliza para organizar la documentación de la Etapa 1 y los avances posteriores del Sistema de Gestión de E-commerce en Go.

**Universidad Internacional del Ecuador (UIDE)**  
Asignatura: Programación Orientada a Objetos 1

## Etapa 1. Planificación

Se definió el alcance de una aplicación de consola orientada a la gestión de productos, inventario, carrito de compras y pedidos. Se estableció una arquitectura modular, el uso de la biblioteca estándar de Go y la persistencia mediante archivos JSON.

## Etapa 2. Desarrollo del sistema

El desarrollo conserva los cuatro módulos definidos inicialmente e incorpora los contenidos de las unidades 2 y 3 de la asignatura.

### Estructuras y responsabilidades

| Estructura | Paquete | Responsabilidad |
| --- | --- | --- |
| Producto | productos | Representar un artículo y proteger sus atributos mediante métodos. |
| Catalogo | productos | Administrar la colección de productos. |
| Registro | productos | Representar los datos destinados al almacenamiento JSON. |
| ErrorStockInsuficiente | inventario | Comunicar errores de disponibilidad de existencias. |
| Item | carrito | Representar un artículo seleccionado y su cantidad. |
| Carrito | carrito | Gestionar la selección de artículos y calcular el total. |
| Pedido | pedidos | Representar una compra confirmada y sus artículos. |

### Aplicación de los contenidos académicos

**Unidad 1.** Las funciones, condicionales y ciclos permiten organizar las operaciones, validar entradas y recorrer colecciones.

**Unidad 2.** Se emplean arrays para las opciones del menú, slices para las colecciones dinámicas, structs para representar entidades y funciones constructoras para inicializar estructuras. Los métodos con receptores por puntero permiten modificar el estado original.

**Unidad 3.** La encapsulación se implementa mediante campos no exportados y métodos de acceso y modificación. El manejo de errores permite rechazar operaciones inválidas sin interrumpir el funcionamiento normal. La interfaz Resumible permite presentar información de productos, artículos del carrito y pedidos mediante un comportamiento común.

### Integración de los módulos

El catálogo proporciona los productos disponibles. El inventario valida las cantidades solicitadas y el carrito conserva los artículos seleccionados. Al confirmar una compra se verifican las existencias, se genera el pedido y se actualiza el inventario. Los productos y pedidos se almacenan en archivos JSON locales.

## Validación del desarrollo

Comprobaciones efectuadas en Windows el 8 de diciembre de 2026:

| Caso | Resultado observado |
| --- | --- |
| Registro y listado | Producto registrado con precio de USD 25,50 y 10 unidades disponibles. |
| Validación de precio | Precio cero rechazado. |
| Validación de existencias | Solicitud de 15 unidades rechazada. |
| Cálculo de compra | Dos unidades por un total de USD 51,00. |
| Confirmación | Pedido n.º 1 registrado. |
| Actualización de inventario | Existencias reducidas a 8 unidades. |
| Persistencia | Pedido y existencias conservados tras reiniciar. |
| Prueba automatizada | Prueba del paquete pedidos superada. |
| Análisis estático | Sin advertencias de go vet. |

Estas comprobaciones evidencian el funcionamiento del flujo principal, sin constituir una cobertura exhaustiva de todas las operaciones.

## Alcance y limitaciones

El proyecto se limita a una simulación académica por consola. No contempla pagos reales, autenticación, envíos ni servicios web. Los archivos JSON se almacenan por separado, sin garantías de atomicidad conjunta ante fallos de escritura.

## Conclusión

El desarrollo da continuidad a la planificación inicial e integra los conceptos de programación funcional, estructuras de datos, encapsulación, interfaces y manejo de errores en una aplicación modular.

La documentación personal, las notas aclaratorias y los videos de entrega no forman parte de esta carpeta pública.

## Recursos académicos

- Material de las unidades 1, 2 y 3 de la asignatura.
- [Documentación oficial de Go](https://go.dev/doc/).
- [Presentación general y referencias del proyecto](../README.md).
