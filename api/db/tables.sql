CREATE TABLE nutritiouz.User (
    id               int           NOT NULL AUTO_INCREMENT,
    name             nvarchar(256) NOT NULL,
    email            nvarchar(256) NOT NULL,
    password         nvarchar(256) NOT NULL,
    height           float         NOT NULL,
    weight           float         NOT NULL,
    description      nvarchar(999) NULL,
    allergies        nvarchar(999) NULL,
    diet_preferences nvarchar(999) NULL,
    birth_date       datetime      NOT NULL,
    created_at       datetime      NOT NULL,
    email_verified   tinyint(1)    NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    UNIQUE KEY unique_email (email)
);

CREATE TABLE nutritiouz.UserFood (
    id          int           NOT NULL AUTO_INCREMENT,
    name        nvarchar(256) NOT NULL,
    weight      int           NOT NULL,
    calories    int           NOT NULL,
    protein     int           NOT NULL,
    carbs       int           NOT NULL,
    fats        int           NOT NULL,
    sort        int           NOT NULL,
    user_id     int           NOT NULL,
    created_at  datetime      NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (user_id) REFERENCES User(id)
);

CREATE TABLE nutritiouz.EmailConfirmationToken (
    id         int           NOT NULL AUTO_INCREMENT,
    user_id    int           NOT NULL,
    token      varchar(64)   NOT NULL,
    expires_at datetime      NOT NULL,
    used       tinyint(1)    NOT NULL DEFAULT 0,
    created_at datetime      NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (user_id) REFERENCES User(id),
    UNIQUE KEY unique_token (token)
);