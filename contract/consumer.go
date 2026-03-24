package contract

import (
    "fmt"
    "net/http"
    "io"
    "encoding/json"
)

type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

// UserClient is the Consumer of the API.
type UserClient struct {
    BaseURL string
}

func (c *UserClient) GetUser(id int) (*User, error) {
    resp, err := http.Get(fmt.Sprintf("%s/users/%d", c.BaseURL, id))
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("bad status: %d", resp.StatusCode)
    }

    body, _ := io.ReadAll(resp.Body)
    var user User
    if err := json.Unmarshal(body, &user); err != nil {
        return nil, err
    }
    return &user, nil
}
