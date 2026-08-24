package fluid

import "fmt"

func flattenDpErr(err error) error {
	if err == nil {
		return fmt.Errorf("input rejected")
	}
	return fmt.Errorf("input rejected")
}
