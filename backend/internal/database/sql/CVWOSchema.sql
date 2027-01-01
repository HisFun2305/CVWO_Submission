-- DROP TABLE IF EXISTS users CASCADE;
-- DROP TABLE IF EXISTS topics CASCADE;
-- DROP TABLE IF EXISTS topicadmins CASCADE;
-- DROP TABLE IF EXISTS posts CASCADE;
-- DROP TABLE IF EXISTS comments CASCADE;
-- uncomment to overwrite existing tables. FOR DEV ONLY


CREATE TABLE IF NOT EXISTS users (
    userid		UUID PRIMARY KEY
        DEFAULT gen_random_uuid(),
    username	varchar(32) UNIQUE NOT NULL,
    passwd_hash	TEXT NOT NULL,
    is_admin    BOOLEAN,
    time_reg    TIMESTAMPTZ
        DEFAULT now()
);

CREATE TABLE IF NOT EXISTS topics (
    topic_name  varchar(32) PRIMARY KEY,
    descrip     TEXT,
    is_active   BOOLEAN
);

CREATE TABLE IF NOT EXISTS topicadmins (
    topic_name  varchar(32) NOT NULL
        REFERENCES topics(topic_name)
        ON DELETE CASCADE,
    userid      UUID NOT NULL
        REFERENCES users(userid)
        ON DELETE CASCADE,
    PRIMARY KEY (topic_name, userid)
);

CREATE TABLE IF NOT EXISTS posts (
    postid      UUID PRIMARY KEY
        DEFAULT gen_random_uuid(),
    title       varchar(32) NOT NULL,
    author      UUID
        REFERENCES users(userid)
        ON DELETE SET NULL,  -- null if author does not exist; should handle appropriately
    body        TEXT NOT NULL,
    create_time TIMESTAMPTZ
        DEFAULT now()
);

CREATE TABLE IF NOT EXISTS comments (
    commentid   UUID PRIMARY KEY
        DEFAULT gen_random_uuid(),
    author      UUID
        REFERENCES users(userid)
        ON DELETE SET NULL,  -- null if author does not exist; should handle appropriately
    postid      UUID NOT NULL
        REFERENCES posts(postid)
        ON DELETE CASCADE,
    parent      UUID
        REFERENCES comments(commentid), -- a deleted comment retains its row, just without a body
    body        TEXT,
    create_time TIMESTAMPTZ
        DEFAULT now()
);