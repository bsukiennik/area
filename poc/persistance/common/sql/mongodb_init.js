// Optional mongosh equivalent of 01_init.sql:  mongosh <uri> --file common/sql/mongodb_init.js
db = db.getSiblingDB("poc");

if (db.users.countDocuments({}) === 0) {
  db.users.insertMany([
    { id: 1, name: "Alice", email: "alice@example.com" },
    { id: 2, name: "Bob",   email: "bob@example.com" },
    { id: 3, name: "Carol", email: "carol@example.com" },
  ]);
}

print(`users: ${db.users.countDocuments({})}`);
