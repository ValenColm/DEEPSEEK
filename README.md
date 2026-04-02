# DeepSeek API con Go (Golang) 🚀

Este proyecto es una implementación sencilla para interactuar con la API de **DeepSeek** utilizando el lenguaje Go. Permite realizar consultas a la IA a través de la terminal de forma interactiva y segura.

## 📋 Requisitos

Antes de empezar, asegúrate de tener instalado:
* **Go** (v1.21 o superior)
* Una **API Key** de [DeepSeek Platform](https://platform.deepseek.com/)
* **WSL2 (Ubuntu)** o terminal de Windows configurada

## 🛠️ Instalación

1. **Clona el repositorio:**
   ```bash
   git clone [https://github.com/tu-usuario/api-sebas.git](https://github.com/tu-usuario/api-sebas.git)
   cd api-sebas

Instala las dependencias:
   go mod tidy

Configura tu API Key:
   Crea un archivo .env en la raíz del proyecto con el siguiente contenido:
   DEEPSEEK_API_KEY=tu_clave_api_aqui

Ejecuta el programa:
   go run test-go.go     o   go run .




   Una vez ejecutado, podrás escribir tus preguntas directamente. Para cerrar el programa, escribe salir.

📂 Estructura del Proyecto

.env: Archivo de configuración para variables de entorno (no subir a GitHub).

.gitignore: Archivo de configuración para variables de entorno (no subir a GitHub).

go.mod: Gestión de módulos y dependencias de Go.

go.sum: Gestión de módulos y dependencias de Go.

test-go.go: Lógica principal del chat e integración con el SDK. 

📦 Librerías Utilizadas
deepseek-go: SDK oficial/comunitario para la API.

godotenv: Para la carga de variables desde el archivo .env.