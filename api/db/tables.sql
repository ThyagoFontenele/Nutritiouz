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

CREATE TABLE healthy.UserFood (
    id          int           NOT NULL AUTO_INCREMENT,
    title       nvarchar(99)  NOT NULL,
    description nvarchar(256) NULL,
    calories    float         NOT NULL,
    protein     float         NOT NULL,
    carbs       float         NOT NULL,
    fats        float         NOT NULL,
    sort        int           NOT NULL,
    user_id     int           NOT NULL,
    created_at  datetime      NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (user_id) REFERENCES User(id)
);