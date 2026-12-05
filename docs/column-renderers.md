# Column Renderers

| Type | Parameters (`?` = optional) | Alias example | Behavior |
| --- | --- | --- | --- |
| `image` | `w?`, `h?`, `r?` | `"User:image(32,32,16)"` | Defaults to 80 × 48 px, radius 0. One size makes a square; omitted slots use defaults. Hover for 800 ms to preview. |
| `link` | — | `"Website:link"` | HTTP, HTTPS or mailto URL. Click to open. |
| `badge` | — | `"Status:badge"` | 16 distinct colors per column, then generated hues; stable within the result set. |
| `tags` | — | `"Tags:tags"` | SQL or JSON array of scalars; five tags plus a remaining count. |
| `progress` | `max?` (> 0) | `"Progress:progress"` | Percentage bar. Omitted maximum uses the column maximum across returned rows; `progress(100)` fixes it at 100. |
| `bgProgress` | `max?` (> 0) | `"Score:bgProgress"` | Background fill with the original value; same maximum rules as `progress`. Nonpositive maxima produce empty bars. |
| `color` | `value?` | `"Status:color"`, `"Name:color(#ff0000)"` | Stable text colors per value like `badge`, or one specified color. Accepts hex (`#RGB`, `#RGBA`, `#RRGGBB`, `#RRGGBBAA`) or a basic name such as `red`. |
| `bg` | `value?` | `"Status:bg"`, `"Region:bg(#2563eb)"` | Cell background: stable colors per value like `badge`, or one specified color for the column. Same color formats as `color`. |
| `font` | `family` (required; comma-separated fallbacks allowed) | `"ID:font(monospace)"` | System font or generic `monospace`, `system-ui`, `sans-serif`, `serif`. Installed names such as `Menlo` or `Courier New` are also accepted; missing fonts fall back. |
| `relativeTime` | — | `"Created:relativeTime"` | Timestamp or ISO date/time text, e.g. `2 hours ago`; frozen at result arrival. |
| `number` | `decimals?` (0–20) | `"Amount:number(2)"` | Thousands separators; without a parameter, preserves decimal places. |

```sql
SELECT
  'https://cdn.jsdelivr.net/gh/faker-js/assets-person-portrait/'
    || CASE i % 2 WHEN 0 THEN 'male' ELSE 'female' END
    || '/64/' || (i % 100)::VARCHAR || '.jpg' AS "Image:image(16,16,3)",
  upper(substr(md5('user_' || i), 1, 6)) AS "Badge:badge",
  substr(md5('U' || random() * 1234), 1, 16) AS "Font:font(monospace)",
  random() * 100 AS "Progress:progress",
  random() * 12345 AS "BGProgress:bgProgress",
  random() * 12345.6789 AS "Amount:number(2)",
  CASE floor(random() * 4)::INTEGER
    WHEN 0 THEN ['Go', 'Java', 'Rust']
    WHEN 1 THEN ['Node.js', 'Bun.js', 'Electron']
    WHEN 2 THEN ['GPT', 'Claude', 'Gemini']
    ELSE ['Vue', 'React', 'Angular']
  END AS "Tags:tags",
  substr(md5('user_' || i), 1, 6) AS "Color:color",
  'Red' AS "Red:color(#e06b75)",
  'Green' AS "Green:color(#98C379)",
  'Blue' AS "Blue:color(#2563eb)",
  substr(md5('user_' || i), 1, 6) AS "BG:bg",
  'Red BG' AS "Red BG:bg(#e06b75)",
  'Green BG' AS "Green BG:bg(#98C379)",
  'Blue BG' AS "Blue BG:bg(#2563eb)",
  'https://github.com/' || i || '/' || substr(md5('user_' || i), 1, 6) as "Link:link",
  now() - (i % 365) * INTERVAL '1 day' AS "RelativeTime:relativeTime"
FROM range(10000) AS t(i);
```
