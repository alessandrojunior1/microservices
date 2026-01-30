-- Script de inicialização dos bancos de dados para os microsserviços

-- Criar databases para cada microsserviço
CREATE DATABASE IF NOT EXISTS `order`;
CREATE DATABASE IF NOT EXISTS payment;
CREATE DATABASE IF NOT EXISTS shipping;

-- Tabela de itens de estoque no banco order
USE `order`;

CREATE TABLE IF NOT EXISTS stock_items (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    product_code VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    unit_price FLOAT NOT NULL,
    quantity INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL
);

-- Inserir dados de exemplo no estoque
INSERT INTO stock_items (product_code, name, unit_price, quantity) VALUES
('PROD001', 'Notebook Dell Inspiron', 3500.00, 50),
('PROD002', 'Mouse Logitech MX Master', 450.00, 100),
('PROD003', 'Teclado Mecânico Redragon', 280.00, 75),
('PROD004', 'Monitor LG 27"', 1200.00, 30),
('PROD005', 'Headset HyperX Cloud', 350.00, 60),
('PROD006', 'Webcam Logitech C920', 400.00, 40),
('PROD007', 'SSD Samsung 1TB', 550.00, 80),
('PROD008', 'Memória RAM 16GB DDR4', 320.00, 90),
('PROD009', 'Cadeira Gamer ThunderX', 1500.00, 25),
('PROD010', 'Hub USB-C 7 portas', 180.00, 120);
