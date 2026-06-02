package service



import (
	"fmt"
	"strings"

	"github.com/mhatrejeets/ticket-booking-service/models"
	"github.com/mhatrejeets/ticket-booking-service/repository"
)

var repo = repository.NewRepository(db)

func Signup(request models.Signup) (string, error) {
	return "", nil
}

func validatePhone(phone string) (error){
	if len(phone) != 10{
		return fmt.Errorf("Invalid Phone number")
	}
	return nil
}

func validateEmail (email string)(error){
	length := len(email)
	if (length<5)&&!(strings.Contains(email, "@"))&&!(strings.Contains(email, ".")) && !(strings.Count("@")!=1) && (email[0]=="@") && (email[0]==".") && (email[length-1]=="@") && (email[length-1]=="."){
		return fmt.Errorf("Invalid email")
	}
	return nil
}

func validateUsername (username string)(error){
	if len(username)<5 {
		return fmt.Errorf("Too short username");
	}
	if repository.IsUniqueUsername(username){
		return nil
	}
	return nil
}