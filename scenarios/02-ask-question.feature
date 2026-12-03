@poc
Feature: Ask a question
  A participant sends an anonymous question of 1 to 280 characters.

  Scenario: A participant asks a question
    Given a participant is in a room
    When the participant asks "What is the next step after the PoC?"
    Then the room shows the question "What is the next step after the PoC?" with 0 upvotes

  Scenario: An empty question is refused
    Given a participant is in a room
    When the participant asks "   "
    Then the participant sees the message "Write a question first"
    And the room has 0 questions

  Scenario: A question longer than 280 characters is refused
    Given a participant is in a room
    When the participant asks a question of 281 characters
    Then the participant sees the message "A question can have at most 280 characters"
    And the room has 0 questions
