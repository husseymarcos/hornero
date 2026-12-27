# Marca

<p align="center">
  <img src="../brand/hornero.svg" alt="Hornero: silueta negra de un hornero sobre fondo amarillo" width="120" />
</p>

## Logo

- **Documentación:** `brand/hornero.svg` (esquinas redondeadas).
- **Íconos:** `brand/hornero-cuadrado.svg` (sin esquinas). No redibujar el pájaro ni agregarle ojos.
- **Generados en `public/`:** `favicon.svg`, `favicon-32x32.png`, `favicon.ico`, `apple-touch-icon.png` (180 px), `icon-192.png`, `icon-512.png` e `icon-512-maskable.png`.
- Los íconos son cuadrados, sin transparencia y a sangre; iOS redondea solo. En el *maskable*, el pájaro queda dentro del 80 % central para que ningún recorte circular corte el pico.
- El amarillo va como fondo con tinta negra encima. **Nunca** se usa amarillo como color de texto sobre papel.

## Colores y roles

Los tokens están en `resources/css/app.css` (`@theme`) y se usan por rol, no por nombre de color.

| Token | Hex | Rol |
| --- | --- | --- |
| `papel` | `#FBF9F0` | Fondo principal de la app y de las tarjetas. |
| `tinta` | `#1B1A16` | Texto principal, bordes fuertes, foco. |
| `tinta-suave` | `#57534A` | Texto secundario, ayudas y etiquetas inactivas. |
| `borde` | `#8D8674` | Bordes de campos, tarjetas y separadores. |
| `acento` | `#FEE504` | Fondo de la acción principal, del ítem activo y de las cifras destacadas; siempre con texto e íconos en `tinta`. |
| `exito` | `#176B3D` | Estado confirmado o guardado. |
| `alerta` | `#8A4B00` | Advertencias y datos a revisar. |
| `error` | `#B3261E` | Errores y acciones destructivas. |

## Tono

Español rioplatense, corto y directo, con voseo ("Agregá", "Elegí", "Comparalos"). Sin signos de exclamación ni tecnicismos innecesarios. Los importes se muestran con `es-AR`.

- **Estado = ícono + palabra**, nunca solo color.
- Los textos tienen contraste mínimo de 4,5:1.
- Las zonas táctiles miden al menos 44 px y los campos usan letra de 16 px o más para que iOS no haga zoom.
- El foco de teclado siempre se ve y se respeta `prefers-reduced-motion`.

## Contrastes medidos

Según la fórmula de luminancia relativa de WCAG 2.1 (mínimo 4,5:1 para texto y 3:1 para componentes):

| Combinación | Contraste |
| --- | ---: |
| `tinta` sobre `papel` | 16,51:1 |
| `tinta` sobre `acento` | 13,62:1 |
| `tinta-suave` sobre `papel` | 7,26:1 |
| `exito` sobre `papel` | 6,21:1 |
| `alerta` sobre `papel` | 6,45:1 |
| `error` sobre `papel` | 6,20:1 |
| Blanco sobre `error` (botón destructivo) | 6,54:1 |
| `borde` sobre `papel` (componentes y bordes) | 3,44:1 |
| `tinta` sobre avisos teñidos (`exito`, `alerta` o `error` al 10 % sobre `papel`) | ≥ 14,07:1 |

Todos cumplen el mínimo. El token `acento` no se usa como texto sobre `papel` (1,21:1), sino siempre como fondo de texto negro.
