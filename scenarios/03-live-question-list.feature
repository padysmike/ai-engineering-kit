@poc
Feature: See the questions live
  Everybody in the room sees every question in one list.
  A new question shows up on every device within 2 seconds, without reloading the page.

  Scenario: Another participant sees a new question without reloading
    Given Alice and Bob are in the same room
    And Bob has the room open
    When Alice asks "Will the slides be shared?"
    Then within 2 seconds Bob sees the question "Will the slides be shared?" with 0 upvotes

  Scenario: A participant who joins later sees the earlier questions
    Given a room with the questions "First question" and "Second question"
    When a participant joins the room with its code
    Then the participant sees the questions "First question" and "Second question"

  Scenario: An empty room says there are no questions yet
    Given a participant is in a room
    When the participant opens the room
    Then the participant sees the message "No questions yet. Ask the first one."
