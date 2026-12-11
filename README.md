<p align="center">
  <img src="resources/images/liquida-icon.webp" alt="Ícono de la app Liquida: delfín de vidrio esmerilado" width="160" />
</p>

<h1 align="center">Liquida</h1>

<p align="center">
  <strong>Motor de cierre de comisiones y liquidaciones para pymes con 5 a 50 vendedores a comisión.</strong><br/>
  Laravel for Go + Inertia.js (React/TS) · Motor de comisiones en Go puro · PDF con marca + CSV de auditoría + portal del vendedor
</p>

---

## ¿Por qué Liquida?

Las pymes con equipos de venta a comisión quedan atrapadas entre planillas frágiles y **herramientas enterprise de más de USD 1.000 al mes** (QuotaPath, CaptivateIQ, Spiff). Cada cierre de mes, el dueño o un administrativo pierde 1 o 2 días limpiando CSVs, conciliando transferencias faltantes, aplicando cambios de tasa sin romper meses anteriores y respondiendo a vendedores que preguntan *"¿de dónde salió este número?"*.

**Liquida** convierte las exportaciones crudas de ventas y transferencias en liquidaciones de comisión verificadas:
- **Importadores guardados**: mapeás las columnas de una exportación CSV/TSV (incluidas las de Excel) una sola vez por espacio de trabajo y reutilizás la plantilla en cada período.
- **Planes con vigencia**: tasas por medio de pago o categoría, repartos, modo de IVA, promociones y ajustes manuales. Cada mes usa siempre el plan que estaba vigente en ese mes.
- **Categorización y bandeja de no clasificados**: reglas exactas y por patrón, más una bandeja donde etiquetás cualquier ítem sin coincidencia antes del cierre.
- **Conciliación previa al cierre**: avisos de cobertura de fechas y datos faltantes, y una **invariante de saldo** estricta. Si los números no cierran al centavo, Liquida no publica.
- **Ritmo a mitad de mes**: compara contra el mismo día del mes anterior y proyecta el volumen y la liquidación de fin de mes.
- **Entregables en los que confían los vendedores**: un deck PDF con la marca, un CSV de auditoría línea por línea y un enlace de solo lectura al portal del vendedor (`/s/{token}`).

## Stack

| Capa | Tecnología | Rol |
|---|---|---|
| **Backend + BD** | [Laravel for Go](https://laravel.com/go) (SQLite) | Un único binario de Go: ORM, migraciones, autenticación, espacios de trabajo, jobs en cola |
| **App web** | **Inertia.js** (React/TS + Tailwind) servida por Laravel for Go | Importadores, planes, bandeja de no clasificados, conciliación, cierre de período, vista de toda la empresa |
| **Motor de dominio** | Go puro (`internal/commission/`) | Cálculo, ritmo, categorización y conciliación con centavos enteros y puntos básicos. Sin dependencias de HTTP ni BD |
| **Trabajo asíncrono** | Colas de Laravel for Go (`jobs/`) | Ingesta de CSV, cálculo del período y generación de liquidaciones en PDF |
| **Experiencia del vendedor** | Portal de solo lectura (`/s/{token}`) | Los vendedores ven su liquidación y descargan el PDF y el CSV de auditoría sin necesidad de cuenta |

## Documentación

- [`AGENTS.md`](AGENTS.md): convenciones del framework, comandos, invariantes de dominio y skills de Laravel Go incluidas (`.agents/skills/`).
- [`docs/PRODUCT_SPEC.md`](docs/PRODUCT_SPEC.md): alcance del producto, clientes objetivo, capacidades del MVP, fuera de alcance y hoja de ruta por fases.
- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md): modelo de datos, organización de paquetes, invariantes de dinero y conciliación, y checklist de verificación de PRs.
- [`docs/BRAND.md`](docs/BRAND.md): identidad visual en español primero, paleta `#5BDCF0`, dirección del delfín mascota y tipografía Geist con cifras tabulares para montos.
- [`resources/images/liquida-icon.webp`](resources/images/liquida-icon.webp): ícono de la app Liquida en vidrio esmerilado.
- **GitHub Issues**: porciones de implementación ordenadas para cada fase de la hoja de ruta.

## Configuración local

```sh
# Copiar el archivo de entorno si no existe
cp -n .env.example .env

# Ejecutar las migraciones
laravel migrate

# Iniciar el servidor web, el worker de colas y el servidor de desarrollo de Vite
npm run dev
```

## Comandos de verificación

```sh
go test ./...
go vet ./...
npm run types:check
npm run check
```
