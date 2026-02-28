package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type MailerService struct {
	// Add fields as necessary, e.g., SMTP client, API keys, etc.
	host  string
	token string
	body  Body
}

type Body struct {
	From Address   `json:"from"`
	To   []Address `json:"to"`

	TemplateUUID string            `json:"template_uuid"`
	TemplateData map[string]string `json:"template_variables"`
}

type Address struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

func (m *MailerService) Address(email, name string) Address {
	return Address{
		Email: email,
		Name:  name,
	}
}
func NewMailerService() *MailerService {
	return &MailerService{
		body: Body{
			To: []Address{},
		},
	}
}

func (m *MailerService) WithHost(host string) *MailerService {
	m.host = host
	return m
}

func (m *MailerService) WithToken(token string) *MailerService {
	m.token = token
	return m
}

func (m *MailerService) From(address Address) *MailerService {
	m.body.From = address
	return m
}

func (m *MailerService) To(address Address) *MailerService {
	m.body.To = append(m.body.To, address)
	return m
}

func (m *MailerService) Template(templateUUID string) *MailerService {
	m.body.TemplateUUID = templateUUID
	return m
}

func (m *MailerService) TemplateVariables(variables map[string]string) *MailerService {
	m.body.TemplateData = variables
	return m
}

func (m *MailerService) Send() error {

	method := "POST"

	d, err := json.Marshal(m.body)
	if err != nil {
		return err
	}
	payload := strings.NewReader(string(d))

	client := &http.Client{}
	defer client.CloseIdleConnections()

	req, err := http.NewRequest(method, m.host, payload)

	if err != nil {
		fmt.Println(err)
		return err
	}
	req.Header.Add("Authorization", "Bearer "+m.token)
	req.Header.Add("Content-Type", "application/json")

	res, err := client.Do(req)
	if err != nil {
		fmt.Println(err)
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return err
	}
	fmt.Println(string(body))

	return nil
}
