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

CREATE TABLE healthy.TrainingDay (
    id          int           NOT NULL AUTO_INCREMENT,
    title       nvarchar(99)  NOT NULL,
    description nvarchar(256) NULL,
    series      nvarchar(99)  NOT NULL,
    repetitions nvarchar(99)  NOT NULL,
    created_by  int           NOT NULL,
    created_at  datetime      NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (created_by) REFERENCES User(id)
);

CREATE TABLE healthy.Activity (
    id            int           NOT NULL AUTO_INCREMENT,
    weight_record float         NULL,
    title         nvarchar(99)  NOT NULL,
    description   nvarchar(256) NOT NULL,
    created_by    int           NOT NULL,
    created_at    datetime      NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (created_by) REFERENCES User(id)
);

CREATE TABLE healthy.TrainingDayActivities (
    training_day_id int NOT NULL,
    activity_id     int NOT NULL,
    PRIMARY KEY (training_day_id, activity_id),
    FOREIGN KEY (training_day_id) REFERENCES TrainingDay(id),
    FOREIGN KEY (activity_id) REFERENCES Activity(id)
);

CREATE TABLE healthy.SeirieHistory (
    number      int           NOT NULL,
    activity_id int           NOT NULL,
    weight      float         NOT NULL,
    repetitions nvarchar(99)  NOT NULL,
    created_at  datetime      NOT NULL,
    PRIMARY KEY (activity_id, number),
    FOREIGN KEY (activity_id) REFERENCES Activity(id)
);