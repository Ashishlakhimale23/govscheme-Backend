-- name: GetUser :one
SELECT * FROM "user" WHERE email = $1 LIMIT 1;

-- name: InsertUser :one
INSERT INTO "user" (username,email,password) VALUES ($1,$2,$3) RETURNING *;


-- name: InsertScheme :one 
INSERT INTO "scheme" (
    title,
    category,
    shortdescription,
    eligibility,
    benefit,
    documents,
    applicationprocess,
    deadline,
    website,
    department,
    contact,
    color
) 
VALUES (
    $1,$2,$3,$4,$5,
    $6,$7,$8,$9,$10,$11,$12
) RETURNING *;

-- name: GetByCategory :many
SELECT * FROM "scheme" WHERE "category" = $1;

-- name: GetSchemeById :one
SELECT * FROM "scheme" WHERE "id" = $1;

-- name: InsertFaqs :one
INSERT INTO "faqs" (question,answer,scheme_id) VALUES($1,$2,$3) RETURNING *;

-- name: GetFaqById :many
SELECT * FROM "faqs" WHERE "scheme_id" = $1;

-- name: GetAllScheme :many
SELECT * FROM "scheme" ;
