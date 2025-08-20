package models

type RequestProduct struct {
	ProductName string `json:"product_name" binding:"required"`
	Category    string `json:"category" binding:"required"`
	Country     string `json:"country" binding:"required"`
	Description string `json:"description"`
	Brand       string `json:"brand" binding:"required"`
	Stock       string `json:"stock" binding:"required"`
	Price       string `json:"price"  binding:"required"`
	Image       string `json:"image"`
}

type RequestGPU struct {
	Product RequestProduct `json:"product"`

	CoreClock        string `json:"core_clock" binding:"required"`
	BoostClock       string `json:"boost_clock" binding:"required"`
	MemoryType       string `json:"memory_type" binding:"required"`
	MemorySize       string `json:"memory_size" binding:"required"`
	PowerConsumption string `json:"power_consumption" binding:"required"`
	InputInterface   string `json:"input_interface" binding:"required"`
	CoolingSystem    string `json:"cooling_system" binding:"required"`
	OutputPorts      string `json:"output_ports" binding:"required"`
	Monitors         string `json:"monitors" binding:"required"`
}

type RequestCPU struct {
	Product RequestProduct `json:"product"`

	Socket           string `json:"socket" binding:"required"`
	CoreCount        string `json:"core_count" binding:"required"`
	ThreadCount      string `json:"thread_count" binding:"required"`
	BaseClock        string `json:"base_clock" binding:"required"`
	BoostClock       string `json:"boost_clock" binding:"required"`
	CacheSize        string `json:"cache_size" binding:"required"`
	PowerConsumption string `json:"power_consumption" binding:"required"`
}

type RequestRAM struct {
	Product RequestProduct `json:"product"`

	Capacity     string `json:"capacity" binding:"required"`
	Speed        string `json:"speed" binding:"required"`
	MemoryType   string `json:"memory_type" binding:"required"`
	CasLatency   string `json:"cas_latency" binding:"required"`
	Voltage      string `json:"voltage" binding:"required"`
	HeatSpreader string `json:"heat_spreader" binding:"required"`
}

type RequestSSD struct {
	Product RequestProduct `json:"product"`

	Capacity       string `json:"capacity" binding:"required"`
	InputInterface string `json:"input_interface" binding:"required"`
	FormFactor     string `json:"form_factor" binding:"required"`
	ReadSpeed      string `json:"read_speed" binding:"required"`
	WriteSpeed     string `json:"write_speed" binding:"required"`
	Endurance      string `json:"endurance" binding:"required"`
	Encryption     string `json:"encryption" binding:"required"`
}

type RequestHDD struct {
	Product RequestProduct `json:"product"`

	Capacity         string `json:"capacity" binding:"required"`
	InputInterface   string `json:"input_interface" binding:"required"`
	FormFactor       string `json:"form_factor" binding:"required"`
	BufferSize       string `json:"buffer_size" binding:"required"`
	RotationSpeed    string `json:"rotation_speed" binding:"required"`
	TransferRate     string `json:"transfer_rate" binding:"required"`
	SeekTime         string `json:"seek_time" binding:"required"`
	PowerConsumption string `json:"power_consumption" binding:"required"`
}

type UserSignUpRequest struct {
	FirstName string `json:"first_name" binding:"required"`
	LastName  string `json:"last_name" binding:"required"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=8"`
}

type CommentRequest struct {
	Message string `json:"message" binding:"required"`
}

type RatingRequest struct {
	Rating uint8 `json:"rating" binding:"required"`
}

type UserDataRequest struct {
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Email      string `json:"email" binding:"email"`
	Phone      string `json:"phone"`
	House      string `json:"house"`
	Street     string `json:"street"`
	City       string `json:"city"`
	State      string `json:"state"`
	PostalCode string `json:"postal_code"`
	Country    string `json:"country"`
}
