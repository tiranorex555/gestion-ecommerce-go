# Sistema de Gestión de E-commerce en Go

![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![Proyecto académico](https://img.shields.io/badge/Proyecto-Académico-16365C)
![Modalidad](https://img.shields.io/badge/Modalidad-Individual-777777)

**Universidad Internacional del Ecuador (UIDE)**  
Facultad de Ciencias Técnicas · Ingeniería en Sistemas de Información  
Asignatura: Programación Orientada a Objetos 1  
Estudiante: Emilio José Tinajero Delgado  
Período académico: octubre 2026 – marzo 2027

## Introducción

Este proyecto consiste en el desarrollo de un sistema de gestión de comercio electrónico en Go (Golang), orientado a simular la administración de productos, el control de inventario y las operaciones básicas de compra mediante una aplicación de consola.

El proyecto da continuidad a la planificación del Aprendizaje Autónomo 1. Su propósito es académico: integrar los conocimientos de las tres primeras unidades de la asignatura mediante un sistema modular, funcional y comprensible, sin dependencias externas.

## Objetivos

**Objetivo general:** desarrollar un sistema básico de gestión de comercio electrónico aplicando los fundamentos de programación funcional y los mecanismos de programación orientada a objetos disponibles en Go.

- Organizar el sistema en módulos con responsabilidades diferenciadas.
- Aplicar estructuras de datos, métodos, constructores y punteros.
- Incorporar encapsulación, manejo de errores e interfaces.
- Conservar la información de productos y pedidos mediante archivos JSON.
- Comprobar la integración de los módulos y documentar el avance en GitHub.

## Evolución del proyecto

| Etapa | Avance |
| --- | --- |
| Unidad 1 — Planificación | Definición del alcance, módulos, funciones, herramientas y estructura inicial del repositorio. |
| Unidad 2 — Desarrollo | Implementación de arrays, slices, structs, métodos, punteros y funciones constructoras. |
| Unidad 3 — Integración | Encapsulación, validaciones, errores personalizados, interfaces y polimorfismo. |
| Comprobación | Ejecución en Windows, simulación de compra, persistencia y prueba automatizada de pedidos. |

**Estado actual:** versión académica funcional con los cuatro módulos integrados y el flujo principal de compra comprobado.

## Módulos y responsabilidades

| Módulo | Estructuras y funcionalidades |
| --- | --- |
| Productos | `Producto`, `Catalogo` y `Registro`: registrar, listar, buscar, actualizar y representar datos para JSON. |
| Inventario | Consulta, validación y actualización de existencias; error personalizado `ErrorStockInsuficiente`. |
| Carrito | `Carrito` e `Item`: agregar, eliminar y modificar cantidades; calcular subtotales y total. |
| Pedidos | `Pedido`: validar, confirmar y registrar compras, conservar artículos y generar resúmenes. |

El archivo `main.go` integra los módulos, administra el menú y coordina la persistencia local.

## Aplicación de los contenidos académicos

| Concepto | Aplicación en el sistema |
| --- | --- |
| Funciones y estructuras de control | Menús, cálculos, validaciones y recorridos. |
| Arrays y slices | Opciones fijas del menú y colecciones dinámicas de productos, artículos y pedidos. |
| Structs y composición | Entidades del dominio y pedidos que contienen artículos del carrito. |
| Métodos y constructores | Inicialización controlada y operaciones asociadas a las estructuras. |
| Punteros y encapsulación | Campos no exportados y modificación mediante métodos como `SetDatos` y `SetStock`. |
| Manejo de errores | `errors.New`, `fmt.Errorf`, `errors.As` y errores personalizados de inventario. |
| Interfaces y polimorfismo | La interfaz `Resumible` permite presentar información de `Producto`, `Item` y `Pedido` mediante un contrato común. |
| Programación funcional | Separación de cálculos de las operaciones de entrada y salida. |

Los importes monetarios se representan mediante centavos enteros para evitar errores de precisión. El carrito conserva el precio capturado al agregar un producto.

## Arquitectura del repositorio

```text
gestion-ecommerce-go/
├── main.go
├── go.mod
├── internal/
│   ├── productos/productos.go
│   ├── inventario/inventario.go
│   ├── carrito/carrito.go
│   └── pedidos/
│       ├── pedidos.go
│       └── pedidos_test.go
├── datos/
│   ├── productos.json
│   └── pedidos.json
├── docs/README.md
├── .gitignore
└── README.md
```

**Tecnologías:** Go, biblioteca estándar, JSON, Git, GitHub y Visual Studio Code.

## Resultados de las pruebas

Las siguientes comprobaciones corresponden a la ejecución realizada en Windows el 8 de diciembre de 2026.

| Comprobación | Resultado observado |
| --- | --- |
| Registro y listado de productos | Teclado registrado con precio de USD 25,50 y stock de 10 unidades. |
| Validación de precio | Precio cero rechazado. |
| Control de existencias | Solicitud de 15 unidades rechazada por stock insuficiente. |
| Carrito de compras | Dos unidades agregadas, total USD 51,00. |
| Confirmación de pedido | Pedido n.º 1 registrado correctamente. |
| Actualización de inventario | Existencias reducidas de 10 a 8 unidades. |
| Persistencia | Pedido y stock conservados después de reiniciar el programa. |
| Prueba automatizada | Paquete de pedidos superó la prueba disponible. |
| Análisis estático | `go vet ./...` sin advertencias. |

Las pruebas cubren el flujo principal de compra; no representan una cobertura exhaustiva de todas las operaciones.

## Ejecución

Requisito: Go 1.22 o superior. Desde la raíz del repositorio:

```bash
go run .
```

Comprobaciones adicionales: `go test ./...` y `go vet ./...`.

La secuencia de demostración se encuentra en la [documentación complementaria](docs/README.md).

## Alcance y limitaciones

El sistema es una simulación académica por consola. No incluye pagos reales, autenticación, envíos ni aplicaciones web o móviles. El carrito es temporal y los productos y pedidos se conservan en archivos JSON separados; su escritura no constituye una transacción atómica ante fallos de almacenamiento.

## Conclusión

El avance permite integrar los contenidos de las tres unidades en una aplicación que representa un proceso básico de comercio electrónico. La organización modular, la validación de datos y el uso de interfaces permiten evidenciar los conceptos estudiados sin ampliar innecesariamente el alcance original.

## Autoría y apoyo tecnológico

Proyecto académico individual. La planificación y el alcance fueron definidos por el estudiante con apoyo de inteligencia artificial, que también intervino en la generación del código y la organización de su documentación. La configuración del ambiente, las pruebas funcionales en Windows y la publicación del código fueron realizadas por el estudiante.

## Referencias y recursos

- Material académico de las unidades 1, 2 y 3 de Programación Orientada a Objetos 1, UIDE.
- McGrath, M. (2021). *Go programming in easy steps: Discover Google's Go language (Golang).* In Easy Steps Limited.
- Go Authors. (s. f.). [Organizing a Go module](https://go.dev/doc/modules/layout).
- Go Authors. (s. f.). [Effective Go](https://go.dev/doc/effective_go).
- ChiaTK. (2016). Curso Go — [Slices](https://www.youtube.com/watch?v=R3nFIJwXm9g), [estructuras](https://www.youtube.com/watch?v=VTFyy1xSTPs), [manejo de errores](https://www.youtube.com/watch?v=wGMAA5dabYc) e [interfaces](https://www.youtube.com/watch?v=cjbQOd9oiFM).
