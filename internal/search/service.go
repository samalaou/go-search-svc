package search

type Store interface {
	Get(id string) (Item, bool)
	Add(Item) error
	Search(q string) []Item
}

type Service struct{ store Store }

func NewService(s Store) *Service { return &Service{store: s} }

func (s *Service) Get(id string) (Item, bool) { return s.store.Get(id) }
func (s *Service) Add(it Item) error          { return s.store.Add(it) }
func (s *Service) Search(q string) []Item     { return s.store.Search(q) }
