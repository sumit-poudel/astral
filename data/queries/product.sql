-- name: InsertProduct :exec
INSERT INTO product (
    pname,
    product,
    cover,
    description,
    seller_id,
    price,
    discount,
    category_id
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: ProductNameTaken :one
SELECT EXISTS (SELECT 1 FROM product WHERE pname = $1 AND seller_id = $2) AS found;

-- name: GetUserProducts :many
SELECT product.pid,product.pname,product.preview,product.product,product.cover,product.description,product.price,product.discount,product.created_at,users.name,users.handle FROM product INNER JOIN users ON product.seller_id = users.uid WHERE users.handle = $1 Limit $2 OFFSET $3;

-- name: GetProducts :many
SELECT product.pid,product.pname,product.preview,product.product,product.cover,product.description,product.price,product.discount,product.created_at,users.name,users.handle FROM product INNER JOIN users ON product.seller_id = users.uid Limit $1 OFFSET $2;

-- name: GetProduct :one
SELECT product.pid,product.pname,product.preview,product.product,product.cover,product.description,product.price,product.discount,product.created_at,users.name,users.handle FROM product INNER JOIN users ON product.seller_id = users.uid WHERE product.pid = $1;
