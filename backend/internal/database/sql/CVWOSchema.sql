CREATE TABLE IF NOT EXISTS users (
    userid		varchar(16) PRIMARY KEY,
    username	varchar(32) UNIQUE NOT NULL,
    passwd_hash	TEXT NOT NULL,
    is_admin    SMALLINT,
    time_reg    TIMESTAMPTZ
        DEFAULT now()
);

CREATE TABLE IF NOT EXISTS topics (
    topic_name  varchar(32) PRIMARY KEY,
    descrip     TEXT,
    is_active   SMALLINT
);

CREATE TABLE IF NOT EXISTS topicadmins (
    topic_name  varchar(32) NOT NULL
        REFERENCES topics(topic_name)
        ON DELETE CASCADE,
    userid      varchar(16) NOT NULL
        REFERENCES users(userid)
        ON DELETE CASCADE,
    PRIMARY KEY (topic_name, userid)
);

CREATE TABLE IF NOT EXISTS posts (
    postid      varchar(16) PRIMARY KEY,
    title       varchar(32) NOT NULL,
    author      varchar(16)
        REFERENCES users(userid)
        ON DELETE SET NULL,  -- null if author does not exist; should handle appropriately
    body        TEXT NOT NULL,
    create_time TIMESTAMPTZ
        DEFAULT now()
);

CREATE TABLE IF NOT EXISTS comments (
    commentid   varchar(16) PRIMARY KEY,
    author      varchar(16)
        REFERENCES users(userid)
        ON DELETE SET NULL,  -- null if author does not exist; should handle appropriately
    postid      varchar(16) NOT NULL
        REFERENCES posts(postid)
        ON DELETE CASCADE,
    parent      varchar(16)
        REFERENCES comments(commentid), -- a deleted comment retains its row, just without a body
    body        TEXT,
    create_time TIMESTAMPTZ
        DEFAULT now()
);