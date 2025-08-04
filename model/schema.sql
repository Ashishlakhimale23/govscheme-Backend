CREATE TABLE IF NOT EXISTS "user" (
  id   SERIAL PRIMARY KEY,
  username VARCHAR(100) NOT NULL,
  email VARCHAR(100) NOT NULL , 
  password VARCHAR NOT NULL,
  created_at timestamp DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS "scheme" (
  id SERIAL PRIMARY KEY,
 title VARCHAR NOT NULL,
 category VARCHAR NOT NULL,
 shortdescription VARCHAR NOT NULL,
 eligibility VARCHAR[] NOT NULL,
 benefit VARCHAR NOT NULL,
 documents VARCHAR[] NOT NULL,
 applicationprocess VARCHAR NOT NULL,
 deadline VARCHAR NOT NULL,
 website VARCHAR NOT NULL,
 department VARCHAR NOT NULL,
 contact VARCHAR NOT NULL,
 color VARCHAR NOT NULL,
 created_at timestamp DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS "faqs" (
  id SERIAL PRIMARY KEY,
  question VARCHAR NOT NULL,
  answer VARCHAR NOT NULL,
  scheme_id INTEGER ,
  CONSTRAINT fk_scheme FOREIGN KEY(scheme_id) REFERENCES scheme(id)
) 