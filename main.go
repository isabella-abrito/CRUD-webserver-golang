package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

type Contact struct {
	Id    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Phone string `json:"phone"`
}

type ContactService struct {
	Contacts map[int]Contact // facilitar o acesso rapido às informaçoes
}

// funcao criar contato
func (c *ContactService) Create(w http.ResponseWriter, r *http.Request) {
	var contact Contact
	err := json.NewDecoder(r.Body).Decode(&contact) //os dados vem em um array de bytes no body e coloca isso no endereço de memoria do contact
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest) //cliente fez uma chamada com o corpo errado
		return                                            //para a execucao
	}

	id := len(c.Contacts) + 1 //gera id sequencial
	contact.Id = id           //adiciona no campo id do contato

	c.Contacts[id] = contact //adiciona o contato na lista de contatos

	w.Header().Set("Content-Type", "application/json") // tipo de estrutura de dados que vai responder
	json.NewEncoder(w).Encode(contact)                 // transofrma struct em bytes para o servidor
	w.WriteHeader(http.StatusCreated)                  // retorna status de que o contato foi criado no servidor
}

func (c *ContactService) List(w http.ResponseWriter, r *http.Request) { //http.ResponseWriter, *http.Request: modificar e responder para o servidor
	w.Header().Set("Content-Type", "application/json")
	var contacts []Contact

	for _, ct := range c.Contacts {
		contacts = append(contacts, ct) // adiciona os contatos novos à lista de contato
	}

	json.NewEncoder(w).Encode(contacts)
}

func (c *ContactService) Get(w http.ResponseWriter, r *http.Request, id int) {
	w.Header().Set("Content-Type", "application/json")

	if val, ok := c.Contacts[id]; ok { //ver se o valor de id existe, ok será verdadeiro
		json.NewEncoder(w).Encode(val)
	} else {
		http.Error(w, "Contact not found", http.StatusNotFound)
	}
}

func (c *ContactService) Delete(w http.ResponseWriter, r *http.Request, id int) {
	w.Header().Set("Content-Type", "application/json")

	if _, ok := c.Contacts[id]; ok {
		delete(c.Contacts, id)
		w.WriteHeader(http.StatusOK)
	} else {
		http.Error(w, "Contact not found", http.StatusNotFound)
	}
}

func (c *ContactService) Update(w http.ResponseWriter, r *http.Request, id int) {
	w.Header().Set("Content-Type", "application/json")

	var contact Contact
	err := json.NewDecoder(r.Body).Decode(&contact)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if _, ok := c.Contacts[id]; ok {
		contact.Id = id
		c.Contacts[id] = contact //atualizando o valor
	} else {
		http.Error(w, "Contact not found.", http.StatusNotFound)
	}
}

func handleUpdateContact(w http.ResponseWriter, r *http.Request, service *ContactService) {
	q := r.URL.Query()
	if q.Get("id") != "" {
		id, _ := strconv.Atoi(q.Get("id"))
		service.Update(w, r, id)
	} else {
		http.Error(w, "Contact not found.", http.StatusNotFound)
	}
}

func handleDeleteContact(w http.ResponseWriter, r *http.Request, service *ContactService) {
	q := r.URL.Query()
	if q.Get("id") != "" {
		id, _ := strconv.Atoi(q.Get("id"))
		service.Delete(w, r, id)
	} else {
		http.Error(w, "Contact not found", http.StatusNotFound)
	}
}

func handleGetContacts(w http.ResponseWriter, r *http.Request, service *ContactService) {
	q := r.URL.Query()     //para buscar por um id específico, deve colocar o id no lugar da query na url, ela está depois do ? --> ?q=...
	if q.Get("id") != "" { //procurando um contato específico
		id, _ := strconv.Atoi(q.Get("id")) //convertendo de string para int
		service.Get(w, r, id)
	} else {
		service.List(w, r) //lista todos os contatos
	}
}

func handleCreateContact(w http.ResponseWriter, r *http.Request, service *ContactService) {
	service.Create(w, r)
}

func main() {

	service := &ContactService{Contacts: make(map[int]Contact)} //definindo valor inicial vazio pro contato

	//estrutura básica de um servidor web
	mux := http.NewServeMux() // mux: recebe varias entradas e define uma saída para elas
	// ServeMux é um multiplexador de requisiçoes HTTP

	mux.HandleFunc("/contacts", func(w http.ResponseWriter, r *http.Request) { //quando fizer um Get com a roda /contacts, vai escrever alguma coisa

		switch r.Method {
		case http.MethodGet: //buscando dados
			handleGetContacts(w, r, service)
		case http.MethodPost: //enviando dados
			handleCreateContact(w, r, service)
		case http.MethodDelete: //deletando dados
			handleDeleteContact(w, r, service)
		case http.MethodPut:
			handleUpdateContact(w, r, service)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}

	})

	log.Fatal(http.ListenAndServe(":8080", mux)) //vai iniciar o servidor na porta 8080
}
