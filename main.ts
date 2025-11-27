/**
 * @author Natnael Debesay
 * @version 1.0.0
 * @date 2025-11-26
 * @fileoverview This program practices with "if" statements and booleans.
 */


// variables
let age = 75;

// start of if structure or block
if (age == 75) {
  // if person is exactly 75 years ("age" is an integer)
  console.log("Ok, Boomer!");
} else if (age>=18) {
  // if person is 18 years or older.
  console.log("You are an adult!");
} else if (age>=13) {
  // if person is 13 years or older.
  console.log("You are a teenager.");
} else {
  // person is not exactly 75 years, or less than 13 years old.
  console.log("You are not an adult!")
}

console.log("\nDone.")
