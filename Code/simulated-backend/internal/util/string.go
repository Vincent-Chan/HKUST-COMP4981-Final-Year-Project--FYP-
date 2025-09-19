package util

func InterfaceSliceToStringSlice(in []interface{}) []string {
	out := make([]string, len(in))
	for i, v := range in {
		if vstr, ok := v.(string); ok {
			out[i] = vstr
		} else {
			out[i] = ""
		}
	}
	return out
}
