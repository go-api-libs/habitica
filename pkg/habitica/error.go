package habitica

import "fmt"

// Error formats as what kind of error it is and what went wrong, such as "NotAuthorized: Not enough mana.".
func (e *Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Err, e.Message)
}
