package model

import (
	
	"time"
	"github.com/google/uuid"
)


type Product struct{

	ID uuid.UUID `json:"id_product"`
	Name string `json:"name"`
	Data_validade time.Time `json:"data_validade"`

}
