CREATE TABLE `order` (
    id int NOT NULL,
    PRIMARY KEY (id)
);

LOCK TABLES `order` READ;
UNLOCK TABLES;

DELIMITER ;;
CREATE PROCEDURE close_orders ()
BEGIN
    DELETE FROM `order`
    WHERE id = 1;
    SELECT id FROM `order`;
END;;
DELIMITER ;
