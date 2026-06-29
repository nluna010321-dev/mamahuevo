# TEMPLATE-BACKEND
Plantilla de backend a ser utilizada en los nuevos módulos de la [Suite](https://github.com/SIGsuite). Cualquier cambio en la implementación o los paquetes utilizados deberán justificarse debídamente.

## Variables de entorno
Cada repositorio debe tener un archivo de ejemplo [.env.example](.env.example), el cual debe contener el formato que requiere el servicio para funcionar.
Para ejecutar se debe crear un archivo **.env**, el cual ya se encuentra en los [archivos ignorados](.gitignore) y evitar ser pusheado al repositorio.

## Comunicación
- **REST**: esta se utiliza para la comunicación con la web y frontend. La implementación es con **Gin**.
- **gRPC**: esta es para la comunicación entre microservicios dentro de la Suite. La implementación es con **Connect**.
- **Jobs**: para las tareas asíncronas. La implementación es con **RabbitMQ**.
- **Eventos**: para el streaming de eventos distribuidos. La implementación es con **Redpanda**.

## Base de datos
Se hará utilización de la base de datos relacional **PostgreSQL 16**.
Cada esquema, con [tablas](scripts/tables.sql), [funciones](scripts/functions.sql), [índices](scripts/indexes.sql), [triggers](scripts/triggers.sql) y [procedimientos almacenados](scripts/procedures.sql) deben escribirse en los respectivos archivos _.sql_.

## Repositorio
La conexión a la base de datos se realiza mediante **PGX V5**.

## Permisos
Los permisos se manejan como **RBAC**, mediante reglas de **Casbin**. Estas son reglas centralizadas que vienen desde el servicio de [Auth](https://github.com/SIGsuite/AUTH-BACKEND), y los cambios se propagan mediante **Redpanda** a los microservicios correspondientes.

Las _policies (p)_ se definen como:
- v0: ID correspondiente al rol
- v1: ruta
- v2: acción
- v3: ID del servicio correspondiente

Los _grouping (g)_ se definen como:
- v0: UUID del usuario
- v1: ID del rol

## Autenticación
Se autentica con **Json Web Token (JWT)**, el token se genera desde el servicio de [Auth](https://github.com/SIGsuite/AUTH-BACKEND) y se decodifica en el servicio correspondiente.
El token contiene los siguiente datos del usuario:
- UUID 
- Legacy ID (para los servicios que dependen de Oracle 11)
- Roles
- Correo

## Documentación
Para el caso de REST, se escribe con **Swagger**, con el objetivo de facilitar las pruebas y disminuir el tiempo para entender la lógica de los endpoints.

## Logging

## Validación

## Auditoría

## Contenerización
Cada repositorio debe tener un [Dockerfile](Dockerfile) para generar la imagen del servicio. Este posteriormente será desplegado dentro del cluster de [Kubernetes](https://github.com/SIGsuite/SIG-DEPLOYMENT).

## Despliegue
### CI

### CD

## Tests unitarios