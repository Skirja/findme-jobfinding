-- Portfolios (ERD §5.8). Every query is scoped to the owning profile.

-- name: ListPortfolios :many
SELECT * FROM portfolios WHERE profile_id = @profile_id ORDER BY created_at DESC, id DESC;

-- name: PortfolioByID :one
SELECT * FROM portfolios WHERE id = @id AND profile_id = @profile_id;

-- name: InsertPortfolio :exec
INSERT INTO portfolios (id, profile_id, title, url, type, description, created_at, updated_at)
VALUES (@id, @profile_id, @title, @url, @type, @description, @created_at, @created_at);

-- name: UpdatePortfolio :exec
UPDATE portfolios
SET title = @title, url = @url, type = @type, description = @description, updated_at = @updated_at
WHERE id = @id AND profile_id = @profile_id;

-- name: DeletePortfolio :execrows
DELETE FROM portfolios WHERE id = @id AND profile_id = @profile_id;
