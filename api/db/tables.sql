CREATE TABLE healthy.User (
    id         int           NOT NULL AUTO_INCREMENT,
    name       nvarchar(256) NOT NULL,
    email      nvarchar(256) NOT NULL,
    password   nvarchar(256) NOT NULL,
    height     float         NOT NULL,
    weight     float         NOT NULL,
    birth_date  datetime      NOT NULL,
    created_at datetime      NOT NULL,
    PRIMARY KEY (id)
);