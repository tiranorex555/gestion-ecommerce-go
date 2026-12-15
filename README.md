# 🦖 Nexcode Commerce — Sistema de Gestión de E-commerce en Go

![Go](https://img.shields.io/badge/Go-1.22%2B-00ADD8?logo=go&logoColor=white)
![Proyecto académico](https://img.shields.io/badge/Proyecto-Académico-16365C)
![Modalidad](https://img.shields.io/badge/Modalidad-Individual-777777)

**Universidad Internacional del Ecuador (UIDE)**  
Facultad de Ciencias Técnicas · Ingeniería en Sistemas de Información  
Asignatura: Programación Orientada a Objetos 1  
Docente: Héctor Guillermo Ávalos Silva  
Estudiante: Emilio José Tinajero Delgado  
Período académico: octubre 2026 – marzo 2027  
Fecha de entrega: 14 de diciembre de 2026

## Introducción

Sistema académico de gestión de comercio electrónico desarrollado en Go. Simula la administración de productos, inventario, carrito de compras y pedidos. Iniciado como aplicación de consola, incorpora una API REST y una interfaz web local bajo la identidad Nexcode Commerce. Integra las cuatro unidades de la asignatura sin dependencias externas de Go.

## Objetivos

**Objetivo general:** desarrollar un sistema básico de gestión de comercio electrónico aplicando programación funcional, mecanismos de orientación a objetos en Go, concurrencia y servicios web.

- Organizar el sistema en módulos con responsabilidades diferenciadas.
- Aplicar estructuras de datos, métodos, constructores y punteros.
- Incorporar encapsulación, manejo de errores e interfaces.
- Conservar productos y pedidos mediante archivos JSON.
- Exponer al menos ocho operaciones REST y verificar su funcionamiento.
- Documentar el desarrollo y demostrar su evolución mediante una interfaz web.

## Evolución del proyecto

| Etapa | Avance |
| --- | --- |
| Unidad 1 — Planificación | Alcance, módulos, funciones, herramientas y repositorio inicial. |
| Unidad 2 — Desarrollo | Arrays, slices, structs, métodos, punteros y constructores. |
| Unidad 3 — Integración | Encapsulación, validaciones, errores personalizados, interfaces y polimorfismo. |
| Unidad 4 — Servicios web | 11 operaciones REST, JSON, concurrencia y pruebas HTTP. |
| Mejora adicional | Identidad Nexcode, ejecutable de consola e interfaz web local. |

**Estado:** versión académica funcional; proyecto destinado a concluir con la entrega de la asignatura.

## Módulos y responsabilidades

| Módulo | Estructuras y funcionalidades |
| --- | --- |
| Productos | `Producto`, `Catalogo` y `Registro`: registrar, listar, buscar, actualizar y representar datos para JSON. |
| Inventario | Consulta, validación y actualización de existencias; error personalizado `ErrorStockInsuficiente`. |
| Carrito | `Carrito` e `Item`: agregar, eliminar y modificar cantidades en consola; calcular subtotales y total. |
| Pedidos | `Pedido`: validar, confirmar y registrar compras, conservar artículos y generar resúmenes. |

## Aplicación de los contenidos académicos

| Concepto | Aplicación |
| --- | --- |
| Funciones y estructuras de control | Menús, cálculos, validaciones y recorridos. |
| Arrays y slices | Opciones fijas y colecciones dinámicas. |
| Structs y composición | Entidades y pedidos que contienen artículos. |
| Métodos, constructores y punteros | Inicialización controlada y modificación de estructuras. |
| Encapsulación | Campos no exportados y métodos `SetDatos` y `SetStock`. |
| Manejo de errores | `errors.New`, `fmt.Errorf`, `errors.As` y errores personalizados. |
| Interfaces y polimorfismo | `Resumible` permite presentar productos, artículos y pedidos mediante un contrato común. |
| Programación funcional | Separación de cálculos de entrada y salida. |
| Concurrencia | Goroutines, canales, `sync.WaitGroup` y `sync.RWMutex`. |
| Servicios HTTP y JSON | `net/http`, `encoding/json` y validación de solicitudes. |
| Testing | `testing` y `net/http/httptest`. |

Los importes se representan en centavos enteros; el carrito conserva el precio capturado al agregar cada producto.

## Arquitectura del repositorio

```text
gestion-ecommerce-go/
├── main.go                       # Consola
├── go.mod
├── cmd/
│   ├── api/                      # Servidor REST y pruebas
│   │   ├── main.go
│   │   ├── api.go
│   │   └── api_test.go
│   └── web/                      # Interfaz web local
│       ├── main.go
│       └── index.html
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
├── Abrir_Nexcode_Web.bat
├── .gitignore
└── README.md
```

**Tecnologías:** Go, biblioteca estándar, HTTP, JSON, HTML, CSS, JavaScript, Git, GitHub y Visual Studio Code.

## Servicios REST

Base local: `http://127.0.0.1:8080`.

| Método | Ruta | Operación |
| --- | --- | --- |
| GET | `/productos` | Listar productos |
| POST | `/productos` | Registrar producto |
| GET | `/productos/{id}` | Buscar producto |
| PUT | `/productos/{id}` | Actualizar producto |
| GET | `/inventario/{id}` | Consultar existencias |
| PUT | `/inventario/{id}` | Actualizar existencias |
| GET | `/carrito` | Consultar artículos y total |
| POST | `/carrito/items` | Agregar artículo |
| DELETE | `/carrito/items/{id}` | Eliminar artículo |
| GET | `/pedidos` | Consultar historial |
| POST | `/pedidos` | Confirmar compra |

## Resultados de las pruebas

### 8 de diciembre de 2026 — Autónomo 2

| Comprobación | Resultado observado |
| --- | --- |
| Registro y listado | Teclado de USD 25,50 y 10 unidades. |
| Validación de precio | Precio cero rechazado. |
| Control de existencias | Solicitud de 15 unidades rechazada. |
| Carrito | Dos unidades, total USD 51,00. |
| Confirmación | Pedido n.º 1 registrado. |
| Inventario | Reducción de 10 a 8 unidades. |
| Persistencia | Pedido y stock conservados tras reiniciar. |
| Prueba automatizada | Prueba del paquete pedidos superada. |
| Análisis estático | `go vet ./...` sin advertencias. |

### 14 de diciembre de 2026 — Unidad 4

| Comprobación | Resultado observado |
| --- | --- |
| Compilación y pruebas | `go build ./...`, `go test -v ./...` y `go vet ./...` completados correctamente antes de incorporar la interfaz web. |
| Servicios REST | 11 operaciones comprobadas manualmente y mediante pruebas automatizadas. |
| Compra REST | Pedido de USD 51,00; stock del teclado reducido de 8 a 6 unidades; carrito vaciado. |
| Registro y actualización | Monitor registrado y actualizado a USD 180,00 con 15 unidades. |
| Eliminación | Artículo retirado del carrito sin eliminar el producto del catálogo. |
| Persistencia | Tres productos y tres pedidos recuperados tras reiniciar el servidor. |
| Concurrencia | Prueba automatizada superada. |
| Interfaz web | Cinco vistas conectadas a la API y comprobadas visualmente. |

Los datos de las pruebas son simulados y pueden diferir de los archivos iniciales del repositorio. Las comprobaciones no representan cobertura exhaustiva ni certificación de seguridad.

## Ejecución

Requisito: Go 1.22 o superior. Ejecutar desde la raíz del repositorio.

**Consola:** `go run .`

**API:** `go run ./cmd/api`

**Interfaz web (Windows):** cerrar instancias anteriores de la consola y la API; ejecutar `Abrir_Nexcode_Web.bat`. Abrir `http://127.0.0.1:8081` si el navegador no se abre automáticamente. Alternativamente, iniciar la API y ejecutar `go run ./cmd/web` en otra terminal.

**Ejecutable de consola:** `go build -o NexcodeCommerce.exe .` (mantener junto a `datos/`).

**Pruebas:** `go test -v ./...` y `go vet ./...`.

## Cumplimiento de los requerimientos académicos

La integración final comprende las cuatro unidades, desde la semana 1 hasta la semana 8, conforme a las instrucciones del proyecto integrador.

| Etapa | Requerimiento | Evidencia en el proyecto |
| --- | --- | --- |
| Unidad 1 — semanas 1 y 2 | Selección, objetivos, módulos, paquetes y programación funcional | Planificación del sistema de E-commerce; cuatro módulos internos y biblioteca estándar de Go. |
| Unidad 2 — semanas 3 y 4 | Codificación, identificación de estructuras y avance funcional | Structs, arrays, slices, métodos, constructores y punteros en los paquetes internos. |
| Unidad 3 — semanas 5 y 6 | Encapsulación, manejo de errores, interfaces y documentación del código | Campos no exportados, validaciones, errores personalizados y contrato Resumible; documentación de las operaciones. |
| Unidad 4 — semanas 7 y 8 | Generación de servicios web e integración del producto final | Once operaciones REST en cmd/api, serialización JSON, concurrencia y pruebas. |
| Semana 8 — entrega | Proyecto completo en GitHub | Código de las cuatro unidades y documentación académica integrada en la rama main. |
| Mejora adicional | Demostración del potencial de evolución | Interfaz web local Nexcode Commerce, con cinco vistas verificadas visualmente. |

El proyecto es individual y concluye con la entrega académica. Las capturas de las pruebas se reservan para el informe de entrega universitaria; el repositorio conserva el código, las tablas y la documentación textual.

## Alcance y limitaciones

Simulación académica local. No incluye autenticación, pagos reales, gestión de envíos ni separación de cuentas. El carrito es compartido y temporal. Los archivos JSON son independientes y no constituyen una transacción atómica conjunta. No ejecutar simultáneamente la consola y la API sobre los mismos archivos. No exponer este prototipo a Internet como un servicio de producción.

## Visualización del futuro

Una posible evolución consistiría en crear una interfaz comercial más limpia, intuitiva y accesible, tomando como referencia la experiencia de compra de plataformas como Amazon: registro de cuentas, inicio y cierre de sesión, recuperación de contraseñas, roles y permisos, catálogo visual, búsqueda, base de datos, pagos y seguimiento de pedidos. La protección de credenciales y sesiones sería prioritaria.

Estas posibilidades son exclusivamente hipotéticas y no constituyen un compromiso de desarrollo posterior. El proyecto concluye con la entrega académica.

## Conclusión

El sistema integra las cuatro unidades y demuestra que una arquitectura modular permite pasar de una aplicación de consola a una API REST y una interfaz web sin reemplazar la lógica empresarial original.

## Autoría y apoyo tecnológico

Este proyecto académico individual forma parte de mi formación en Ingeniería en Sistemas de Información en la Universidad Internacional del Ecuador (UIDE).

Durante el desarrollo del proyecto, utilicé herramientas de inteligencia artificial como apoyo para comprender y reforzar los conceptos estudiados antes de aplicarlos. También recibí asistencia durante el desarrollo, en la organización y revisión del informe académico y en la actualización de la documentación del repositorio, incluyendo los archivos README.

La planificación, las decisiones de diseño, la configuración del entorno de desarrollo, la ejecución de las pruebas, la comprobación de los resultados y la publicación del proyecto estuvieron bajo mi responsabilidad.

## Referencias y recursos

- Material académico de las unidades 1, 2, 3 y 4 de Programación Orientada a Objetos 1, UIDE.
- McGrath, M. (2021). *Go programming in easy steps: Discover Google's Go language (Golang).* In Easy Steps Limited.
- Go Authors. (s. f.). [Organizing a Go module](https://go.dev/doc/modules/layout).
- Go Authors. (s. f.). [Effective Go](https://go.dev/doc/effective_go).
- ChiaTK (2016). Curso Go — [Slices](https://www.youtube.com/watch?v=R3nFIJwXm9g), [estructuras](https://www.youtube.com/watch?v=VTFyy1xSTPs), [manejo de errores](https://www.youtube.com/watch?v=wGMAA5dabYc), [interfaces](https://www.youtube.com/watch?v=cjbQOd9oiFM), [goroutines](https://www.youtube.com/watch?v=QmKfNIwt6OQ), [canales](https://www.youtube.com/watch?v=b3t5PE5pRAg) y [servidor web](https://www.youtube.com/watch?v=Z21_2Zy1lO4).
- [Documentación académica complementaria](docs/README.md).
