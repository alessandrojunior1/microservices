package domain

type StockItem struct {
    ID          int64   `json:"id"`
    ProductCode string  `json:"product_code"`
    Name        string  `json:"name"`
    UnitPrice   float32 `json:"unit_price"`
    Quantity    int32   `json:"quantity"`
}