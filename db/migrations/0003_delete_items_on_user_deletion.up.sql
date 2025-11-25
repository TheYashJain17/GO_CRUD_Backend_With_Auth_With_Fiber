ALTER table items 
DROP CONSTRAINT IF EXISTS items_owner_id_fkey;


ALTER TABLE items
ADD CONSTRAINT items_owner_id_fkey
FOREIGN KEY (owner_id)
REFERENCES users(id)
ON DELETE CASCADE;