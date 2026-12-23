# AttributeSetter Plugin

The `attributesetter` plugin is a [Goa v3](https://github.com/goadesign/goa/tree/v3) plugin
that generates a setter method for each attribute.

## Enabling the Plugin

To enable the plugin, import it as follows:

```go
import (
	_ "github.com/tchssk/goaplugins/v3/attributesetter"
	. "goa.design/goa/v3/dsl"
)
```

## Choosing Attributes

By default, the plugin generates a setter for every attribute.
Use the `attributesetter:generate` Meta to choose attributes in one of two ways.

### Exclude Some Attributes

Set the Meta to `"false"` on each attribute that does not need a setter:

```go
var User = Type("User", func() {
	Attribute("name", String)
	Attribute("password", String, func() {
		Meta("attributesetter:generate", "false")
	})
})
```

The plugin generates `SetName` but not `SetPassword`.

### Generate Only Some Attributes

Set the Meta to `"false"` on the API. Then set it to `"true"` on each attribute that needs a setter:

```go
var _ = API("example", func() {
	Meta("attributesetter:generate", "false")
})

var User = Type("User", func() {
	Attribute("name", String)
	Attribute("token", String, func() {
		Meta("attributesetter:generate", "true")
	})
})
```

The plugin generates `SetToken` but not `SetName`.

### Precedence

The plugin uses the first setting that exists in this order:

1. The Meta on the attribute.
2. The Meta on the API.
3. The default, which generates a setter.

Only the value `"false"` turns a setter off. Any other value, or a Meta without a value, generates a setter.
