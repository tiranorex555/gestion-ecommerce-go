# Documentación académica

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

### Validación del desarrollo — 8 de diciembre de 2026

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

## Etapa 3. Integración final — Unidad 4

La API reutiliza los cuatro paquetes internos mediante `cmd/api`, conservando la aplicación de consola. Se implementan once operaciones REST, tres más que el mínimo de la actividad.

### Concurrencia y sincronización

El servidor HTTP atiende solicitudes concurrentes. La estructura `API` protege el catálogo, carrito e historial mediante `sync.RWMutex`: las consultas usan bloqueos de lectura y las modificaciones bloqueos exclusivos. En la confirmación del pedido, dos goroutines serializan las representaciones de productos y pedidos mediante `json.MarshalIndent`; un canal transporta los resultados y `sync.WaitGroup` coordina su cierre. Se comprueban los resultados antes de iniciar la escritura.

### Serialización y errores

`json.Marshal`, `json.Unmarshal`, `json.MarshalIndent` y `json.NewDecoder` permiten intercambiar y almacenar información. La API valida identificadores, existencias, campos desconocidos y tamaño de solicitudes. Utiliza respuestas HTTP 200, 201, 400, 404, 409 y 500 según corresponda. El registro público `productos.Registro` permite representar datos sin abandonar la encapsulación del dominio.

### Servicios implementados

| Método | Ruta | Función del sistema |
| --- | --- | --- |
| GET | `/productos` | Listar catálogo |
| POST | `/productos` | Registrar producto |
| GET | `/productos/{id}` | Buscar producto |
| PUT | `/productos/{id}` | Actualizar datos |
| GET | `/inventario/{id}` | Consultar stock |
| PUT | `/inventario/{id}` | Actualizar stock |
| GET | `/carrito` | Consultar artículos y total |
| POST | `/carrito/items` | Agregar artículo |
| DELETE | `/carrito/items/{id}` | Retirar artículo |
| GET | `/pedidos` | Consultar historial |
| POST | `/pedidos` | Confirmar compra |

### Testing y validación — 14 de diciembre de 2026

Las pruebas automatizadas emplean `testing` y `net/http/httptest`. En Windows se comprobó la compilación, las pruebas y el análisis estático antes de añadir el frontend. La validación manual utilizó navegador y curl.

| Caso | Resultado observado |
| --- | --- |
| Consultas HTTP | Catálogo, producto individual, stock, carrito e historial accesibles. |
| Creación de pedido | Dos teclados por USD 51,00; respuesta 201; stock de 8 a 6. |
| Registro | Monitor de USD 150,00, 10 unidades. |
| Actualización | Monitor Gamer de USD 180,00, 15 unidades. |
| Eliminación de artículo | Carrito vacío y total cero. |
| Reinicio del servidor | Tres productos, tres pedidos y USD 177,00 en ventas simuladas conservados. |
| Concurrencia | Prueba automatizada superada. |

Las cifras corresponden al estado local durante las pruebas, no necesariamente a los archivos iniciales publicados. No se afirma cobertura total ni ejecución del detector de carreras.

## Mejora adicional: interfaz Nexcode Commerce

La consola incorpora una identidad visual T-Rex y puede compilarse como ejecutable independiente. La interfaz web local, desarrollada con HTML, CSS y JavaScript, consume la API mediante el servidor de `cmd/web`. Sus cinco vistas —panel general, productos, inventario, carrito y pedidos— se comprobaron visualmente con datos reales del prototipo. El panel permite observar el inventario y las ventas simuladas. La interfaz no sustituye los paquetes de negocio.

## Cronograma académico

| Semana | Unidad | Actividad |
| --- | --- | --- |
| 1 | 1 | Selección y delimitación del sistema. |
| 2 | 1 | Planificación de módulos, funciones y paquetes. |
| 3 | 2 | Codificación y estructuras. |
| 4 | 2 | Métodos, constructores y punteros. |
| 5 | 3 | Encapsulación e interfaces. |
| 6 | 3 | Validaciones, persistencia y comprobaciones. |
| 7 | 4 | Diseño de servicios REST y concurrencia. |
| 8 | 4 | Integración, pruebas, interfaz y entrega. |

Distribución académica reconstruida a partir de las etapas del proyecto.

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

Simulación académica local. No contempla pagos reales, autenticación ni envíos. El carrito es temporal y compartido; los archivos JSON se almacenan por separado. La API utiliza archivos temporales y una compensación ante determinados errores de escritura, sin garantizar atomicidad conjunta. No se debe ejecutar la consola y la API simultáneamente sobre los mismos datos ni exponer el prototipo a Internet.

## Visualización del futuro

Hipotéticamente, el sistema podría evolucionar hacia una interfaz comercial más limpia, amigable y accesible, inspirada en la experiencia de compra de Amazon. Podría incorporar cuentas, inicio y cierre de sesión, recuperación de contraseñas, protección de credenciales, sesiones seguras, roles y permisos, catálogo visual, base de datos, pagos y seguimiento de pedidos. Estas propuestas quedan exclusivamente como proyección escrita; no existe compromiso de continuar el desarrollo después de la entrega académica.

## Conclusión

El proyecto integra programación funcional, estructuras de datos, encapsulación, interfaces, errores, concurrencia, serialización y servicios web. La incorporación de una interfaz conectada demuestra las posibilidades de evolución de la arquitectura original sin ampliar el alcance más allá de la demostración académica.

La documentación personal, las notas aclaratorias y los videos de entrega no forman parte de esta carpeta pública.

## Autoría y apoyo tecnológico

Este proyecto académico individual forma parte de mi formación en Ingeniería en Sistemas de Información en la Universidad Internacional del Ecuador (UIDE).

Durante el desarrollo del proyecto, utilicé herramientas de inteligencia artificial como apoyo para comprender y reforzar los conceptos estudiados antes de aplicarlos. También recibí asistencia durante el desarrollo, en la organización y revisión del informe académico y en la actualización de la documentación del repositorio, incluyendo los archivos README.

La planificación, las decisiones de diseño, la configuración del entorno de desarrollo, la ejecución de las pruebas, la comprobación de los resultados y la publicación del proyecto estuvieron bajo mi responsabilidad.

## Recursos académicos

- Material de las unidades 1, 2, 3 y 4 de la asignatura.
- [Documentación oficial de Go](https://go.dev/doc/).
- [Presentación general y referencias del proyecto](../README.md).
