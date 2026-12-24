## What gets flattened

### Schemas

Inline schemas are moved to `components/schemas` when they contain meaningful structure. Simple scalar types (`integer`, `number`, `boolean`, plain `string`) stay inline to keep the spec readable. A schema is moved when it is:

- an **object** with properties
- a **string** or **array of strings** with `enum` values
- an **array of objects**
- an **array of a component**, named the component's plural: a list of `Order` becomes
  `Orders`, or refers to an `Orders` that is the same list but for its description, which
  then stays beside the reference; a list of a list, or of a name that takes no s such as
  `PageWithChildren`, is named the component and `List`; where another list, with other
  bounds, holds that name, the list is named after its property

The entries of an `allOf` and the alternatives of a `oneOf` or `anyOf` are moved by
the same rules, so each shaped one gets a name of its own, and so are the schema of
an object's keys (`propertyNames`) and the schema a value must not match (`not`). An
`allOf` thus ends up as a list of references, plus any entry with no shape of its own,
such as `{"required": ["id"]}`.

A `oneOf` or `anyOf` of one schema and `null` is that schema, which may also be null:
it stays where it is, and only its schema is moved, by the same rules, taking the
description along if it has none of its own. A nullable string stays inline, and a
nullable object becomes `{"anyOf": [{"$ref": …}, {"type": "null"}]}`.

**Before:**

```json
{
  "paths": {
    "/pets": {
      "post": {
        "operationId": "createPet",
        "responses": {
          "400": {
            "description": "Bad request",
            "content": {
              "application/json": {
                "schema": {
                  "type": "object",
                  "properties": {
                    "error": { "type": "string" }
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}
```

**After:**

```json
{
  "paths": {
    "/pets": {
      "post": {
        "operationId": "createPet",
        "responses": {
          "400": {
            "$ref": "#/components/responses/CreatePetBadRequest"
          }
        }
      }
    }
  },
  "components": {
    "responses": {
      "CreatePetBadRequest": {
        "description": "Bad request",
        "content": {
          "application/json": {
            "schema": {
              "$ref": "#/components/schemas/CreatePetBadRequest"
            }
          }
        }
      }
    },
    "schemas": {
      "CreatePetBadRequest": {
        "type": "object",
        "properties": {
          "error": { "type": "string" }
        }
      }
    }
  }
}
```

### Responses

Every inline response object is moved to `components/responses`. The generated name combines the operation ID and the HTTP status text:

```
{OperationID}{StatusText}
```

Examples: `CreatePetBadRequest`, `GetMeUnauthorized`.

The schema of a response's content takes the same name in `components/schemas`, unless
it has a `title`. The two sections keep them apart, so neither needs a suffix. Every
response other than a success (`2XX`) always has its schema promoted to components;
a success response only promotes a complex schema.

### Request bodies

Inline request bodies are moved to `components/requestBodies`, named after the
operation ID alone:

```
{OperationID}
```

Example: `CreatePet`. Its schema takes the same name in `components/schemas`, unless it
has a `title`.

### Parameters

Inline parameters are moved to `components/parameters` using the parameter's own `name` field.

Component parameters that *every* operation of a path refers to are hoisted up
to that path item's shared `parameters` list, and the per-operation references removed.

### Webhooks and callbacks

The operations of a webhook, of a callback and of a component path item are
flattened as a path's are. One without an `operationId` takes the webhook's name,
the component's name, or its operation's ID and the callback's name, so a
callback `onEvent` of `subscribe` gives `SubscribeOnEvent` and
`SubscribeOnEventNoContent`.

### Headers

The schema or content of a response's header is named after the response and
the header, as `SubscribeCreatedXPlan`; a component header's after itself, as
`XRegion`; and a header of a form's part after the form and the part, as
`UploadFileXKind`. As anywhere, a scalar stays where it is.

### Common path prefix

If every path in the document begins with the same segment — a version prefix such
as `/v1`, for example — that segment is stripped from the path keys and appended to
each server URL instead, those of a single path or operation included. The effective URLs
are unchanged; the paths just stop repeating themselves. A segment with a parameter, as
`/{tenant}`, stays in the paths, and so does everything where the document names no server.

## Name generation

All names are converted to Go-style PascalCase (e.g., `create pet bad request` → `CreatePetBadRequest`). If the generated name is already taken, a numeric suffix is appended (`Name2`, `Name3`, …) to avoid collisions.

A property's schema is named by its parent plus the property (`PetOwner`), or by the property alone where its name
has two words or more and is free (`motion_adjustments` → `MotionAdjustments`): such a name says what the schema is
without its parent. A union keeps its parent (`PetLastRunAt`), as its property says what the value means rather than
what it is.

An `allOf` entry is named by its parent, the keyword and its position (`PetAllOf1`). A `oneOf` or `anyOf` alternative is named by its `title` if it has one (`"A person"` → `APerson`), and otherwise the same way (`PetOneOf1`). The schema of an object's keys is named after the object plus `Key` (`PetKey`), and a `not` schema plus `Not` (`PetNot`).

## Error reporting

Errors include the full JSON path to the offending field, powered by [`errpath`](https://github.com/MarkRosemaker/errpath):

```
paths["/pets"].GET.responses["400"].content["application/json"].schema: unimplemented schema type "foo"
```

## The openapi family

| Module | Purpose |
|---|---|
| [openapi](https://github.com/MarkRosemaker/openapi) | Parse, validate, and write OpenAPI 3.x specifications |
| [openapi-compare](https://github.com/MarkRosemaker/openapi-compare) | Compare specification objects — exact equality and shape equivalence |
| [openapi-edit](https://github.com/MarkRosemaker/openapi-edit) | Safe structural edits, such as renaming a schema and rewriting every `$ref` to it |
| **openapi-flatten** (this module) | Promote inline definitions into named `components` entries |
| [openapi-compress](https://github.com/MarkRosemaker/openapi-compress) | Deduplicate and merge equivalent component schemas |
| [openapi-merge](https://github.com/MarkRosemaker/openapi-merge) | Merge schemas that were inferred independently from different samples |
| [openapi-enrich](https://github.com/MarkRosemaker/openapi-enrich) | Infer specification content from observed HTTP traffic |
| [openapi-codegen](https://github.com/MarkRosemaker/openapi-codegen) | Generate Go types, clients, and servers from a specification |

Flattening naturally produces near-duplicate components, since the same shape
promoted from two places gets two names. Running
[`openapi-compress`](https://github.com/MarkRosemaker/openapi-compress) afterwards
collapses them again — the two are designed to be used in that order.
