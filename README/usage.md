To install the library, use the following command:

```shell
go get github.com/go-api-libs/habitica/pkg/habitica
```

The client reads the user ID and API token of your Habitica account from `HABITICA_USER_ID` and `HABITICA_API_KEY`, or
takes them with `habitica.WithAPIUser` and `habitica.WithAPIKey`. The token gives full access to the account.

### Example: Score the Dailies Due

```go
package main

import (
	"context"
	"fmt"

	"github.com/go-api-libs/habitica/pkg/habitica"
)

func main() {
	c, err := habitica.NewClient()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	tasks, err := c.ListTasks(ctx, &habitica.ListTasksParams{Type: habitica.TaskListTypeDailies})
	if err != nil {
		panic(err)
	}

	for _, task := range tasks.Data {
		if !task.IsDue || task.Completed {
			continue
		}

		if _, err := c.ScoreTask(ctx, task.ID, habitica.DirectionUp); err != nil {
			panic(err)
		}

		fmt.Println("Done:", task.Text)
	}
}
```

### Debug mode

Most calls were written from Habitica's documentation, which does not say what they answer with. Without debug mode,
such a call can return an error although Habitica did what it was asked, since the client does not know the answer. With
`habitica.WithDebugFile("habitica.json")`, it decodes what it knows and adds the call to that file, its credentials
masked, from which the specification can learn the answer.
