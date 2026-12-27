INSERT INTO items (code, name, description, price, stock, status)
VALUES
    ('ITEM-001', 'Draft Notebook', 'A notebook awaiting publication.', 1200, 25, 'draft'),
    ('ITEM-002', 'Published Pen', 'A pen available for customers.', 300, 100, 'published'),
    ('ITEM-003', 'Archived Planner', 'A retired planner edition.', 1800, 0, 'archived')
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description,
    price = EXCLUDED.price,
    stock = EXCLUDED.stock,
    status = EXCLUDED.status;
