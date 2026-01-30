module github.com/alessandrojunior1/microservices/order

require github.com/alessandrojunior1/microservices-proto/golang/order v0.0.0-00010101000000-000000000000

require (
	filippo.io/edwards25519 v1.1.0 // indirect
	github.com/go-sql-driver/mysql v1.8.1 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	golang.org/x/net v0.48.0 // indirect
	golang.org/x/sys v0.39.0 // indirect
	golang.org/x/text v0.32.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20251202230838-ff82c1b0f217 // indirect
	google.golang.org/protobuf v1.36.11 // indirect
)

replace github.com/alessandrojunior1/microservices-proto/golang/order => ../../microservices-proto/microservices-proto/golang/order

require (
	github.com/alessandrojunior1/microservices-proto/golang/payment v0.0.0-00010101000000-000000000000
	github.com/alessandrojunior1/microservices-proto/golang/shipping v0.0.0-00010101000000-000000000000
	github.com/grpc-ecosystem/go-grpc-middleware v1.4.0
	google.golang.org/grpc v1.78.0
	gorm.io/driver/mysql v1.6.0
	gorm.io/gorm v1.30.0
)

replace github.com/alessandrojunior1/microservices-proto/golang/payment => ../../microservices-proto/microservices-proto/golang/payment

replace github.com/alessandrojunior1/microservices-proto/golang/shipping => ../../microservices-proto/microservices-proto/golang/shipping

go 1.25.1
