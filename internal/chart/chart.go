package chart

// Field is a single "&key=value" entry.
type Field struct {
	Key   string
	Value string
}

// Chart is a collection of fields on a maidata.txt file.
type Chart struct {
	fields []Field
	bom    bool
}

// Get returns the value of the first field with the given key.
func (c *Chart) Get(key string) (string, bool) {
	for _, f := range c.fields {
		if f.Key == key {
			return f.Value, true
		}
	}
	return "", false
}

// Set replaces the value of the first field with the given key.
func (c *Chart) Set(key, value string) {
	for i := range c.fields {
		if c.fields[i].Key == key {
			c.fields[i].Value = value
			return
		}
	}
	c.fields = append(c.fields, Field{Key: key, Value: value})
}

// GetTitle returns the &title value.
func (c *Chart) GetTitle() string {
	v, _ := c.Get("title")
	return v
}

// GetArtist returns the &artist value.
func (c *Chart) GetArtist() string {
	v, _ := c.Get("artist")
	return v
}
