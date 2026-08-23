package clone

func Strings(in []string) []string {
	if in == nil {
		return nil
	}
	o := make([]string, len(in))
	copy(o, in)
	return o
}

func StringMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	o := make(map[string]string, len(m))
	for k, v := range m {
		o[k] = v
	}
	return o
}
