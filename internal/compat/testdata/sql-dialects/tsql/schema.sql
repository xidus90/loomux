CREATE TABLE [dbo].[parts] (
    id int PRIMARY KEY
);
GO

CREATE VIEW dbo.first_part AS
SELECT p.id
FROM dbo.parts AS p
QUALIFY ROW_NUMBER() OVER (ORDER BY p.id) = 1;
GO
