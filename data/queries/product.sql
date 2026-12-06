-- name: InsertProduct :exec
INSERT INTO product (pname,product,cover,description,seller_id,price) VALUES ($1,$2,$3,$4,$5,$6);

-- name: ProductNameTaken :one
SELECT EXISTS (SELECT 1 FROM product WHERE pname = $1 AND seller_id = $2) AS found;

-- name: GetProduct :many
SELECT * FROM product Limit $1 OFFSET $2;
