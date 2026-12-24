- **Promotes inline schemas** to `components/schemas`, leaving simple scalars in place
- **Promotes responses, request bodies, and parameters** to their respective `components` sections
- **Flattens webhooks, callbacks and headers** as it does paths: their operations' bodies, responses and
  parameters, and the schemas of response, component and encoding headers
- **Generates readable PascalCase names** with automatic collision avoidance, and,
  if asked, marks each with where it came from (`x-flattened-from`)
- **Hoists shared parameters**, those every operation on a path refers to, up to the path item
- **Normalizes a common path prefix** (such as `/v1`) into the server URLs
- **Reports errors with the full JSON path** to the offending field
