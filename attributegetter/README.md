# AttributeGetter Plugin

The `attributegetter` plugin is a [Goa v3](https://github.com/goadesign/goa/tree/v3) plugin
that generates getter method for each attribute.

## Enabling the Plugin

To enable the plugin, import it as follows:

```go
import (
	_ "github.com/tchssk/goaplugins/v3/attributegetter"
	. "goa.design/goa/v3/dsl"
)
```

## Choosing Attributes

By default, the plugin generates a getter for every attribute.
Use the `attributegetter:generate` Meta to choose attributes in one of two ways.

### Exclude Some Attributes

Set the Meta to `"false"` on each attribute that does not need a getter:

```go
var User = Type("User", func() {
	Attribute("name", String)
	Attribute("password", String, func() {
		Meta("attributegetter:generate", "false")
	})
})
```

The plugin generates `GetName` but not `GetPassword`.

### Generate Only Some Attributes

Set the Meta to `"false"` on the API. Then set it to `"true"` on each attribute that needs a getter:

```go
var _ = API("example", func() {
	Meta("attributegetter:generate", "false")
})

var User = Type("User", func() {
	Attribute("name", String)
	Attribute("token", String, func() {
		Meta("attributegetter:generate", "true")
	})
})
```

The plugin generates `GetToken` but not `GetName`.

### Precedence

The plugin uses the first setting that exists in this order:

1. The Meta on the attribute.
2. The Meta on the API.
3. The default, which generates a getter.

Only the value `"false"` turns a getter off. Any other value, or a Meta without a value, generates a getter.
