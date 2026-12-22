-- Remove tags that no document carries.
DELETE FROM tags
 WHERE NOT EXISTS (SELECT 1 FROM document_tags dt WHERE dt.tag_id = tags.id);
