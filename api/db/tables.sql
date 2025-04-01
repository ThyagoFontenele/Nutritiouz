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

CREATE TABLE healthy.UserWorkout (
    id          int           NOT NULL AUTO_INCREMENT,
    title       nvarchar(99)  NOT NULL,
    description nvarchar(256) NULL,
    sort        int           NOT NULL,
    created_by  int           NOT NULL,
    created_at  datetime      NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (created_by) REFERENCES User(id),
    CONSTRAINT UC_Sort UNIQUE (sort)
);

CREATE TABLE healthy.Activity (
    id            int           NOT NULL AUTO_INCREMENT,
    title         nvarchar(99)  NOT NULL,
    description   nvarchar(256) NOT NULL,
    series        nvarchar(99)  NOT NULL,
    repetitions   nvarchar(99)  NOT NULL,
    video_url     nvarchar(256) NULL,
    weight_record float         NULL,
    created_by    int           NOT NULL,
    created_at    datetime      NOT NULL,
    PRIMARY KEY (id),
    FOREIGN KEY (created_by) REFERENCES User(id)
);

CREATE TABLE healthy.WorkoutActivities (
    workout_id  int NOT NULL,
    activity_id int NOT NULL,
    sort        int NOT NULL,
    PRIMARY KEY (workout_id, activity_id),
    FOREIGN KEY (workout_id) REFERENCES UserWorkout(id),
    FOREIGN KEY (activity_id) REFERENCES Activity(id),
    CONSTRAINT UC_WorkoutActivitySort UNIQUE (sort, workout_id)
);

CREATE TABLE healthy.SerieHistory (
    number      int           NOT NULL,
    activity_id int           NOT NULL,
    weight      float         NOT NULL,
    repetitions nvarchar(99)  NOT NULL,
    created_at  datetime      NOT NULL,
    PRIMARY KEY (activity_id, number),
    FOREIGN KEY (activity_id) REFERENCES Activity(id)
);