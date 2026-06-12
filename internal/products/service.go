package products
import "context"

type Service interface {
	ListProducts(ctx context.Context)(error)
}

type srv struct{
	//Repository
}
func NewService() Service {
	return &srv{

	}
}	

func (s *srv) ListProducts(ctx context.Context) error {
	return nil
}