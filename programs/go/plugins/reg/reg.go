package reg

// Msg is what a plugin is sent: a text and a number.
type Msg struct {
	Text string
	N    int
}

// Cfg is the configuration that a factory gets: a file path and a network address.
type Cfg struct {
	Path string
	Addr string
}

// Plugin takes messages; the file, net and db plugins and the decorators are Plugins.
type Plugin interface {
	Send(m Msg)
}

// Factory builds a plugin from a configuration.
type Factory func(c Cfg) Plugin

type entry struct {
	name string
	build func(c Cfg) Plugin
}

// Registry holds the factories in a slice, in the order they were registered, and the one that an unknown name gets.
type Registry struct {
	entries []entry
	Default func(c Cfg) Plugin
}

// Register adds a factory under a name.
func (r *Registry) Register(name string, f Factory) {
	r.entries = append(r.entries, entry{name, f})
}

// Bind gives a concrete plugin type P, which the bound Plugin allows, to the registry as a Plugin.
func Bind[P Plugin](p P) Plugin {
	return Plugin(p)
}

// Open builds the plugin of a name, or the default one when no factory has that name.
func (r *Registry) Open(name string, c Cfg) Plugin {
	for _, e := range r.entries {
		if e.name == name {
			return e.build(c)
		}
	}
	return r.Default(c)
}
