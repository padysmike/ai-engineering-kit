@poc
Feature: Post questions anonymously
  Participants send questions to a room. Others see only the text.

  Scenario: A posted question is shown to others as text only
    Given a room with the participants Ana and Ben
    When Ana posts the question "Will the slides be shared?"
    And Ben loads the room
    Then Ben sees the question "Will the slides be shared?"
    And what Ben receives about that question does not identify Ana or Ana's browser

  Scenario: A question of 280 characters is accepted
    Given a room with the participant Ana
    When Ana posts a question of 280 characters
    Then the room shows that question in full

  Scenario: A question of 281 characters is refused
    Given a room with the participant Ana
    When Ana posts a question of 281 characters
    Then Ana is told that a question can have at most 280 characters
    And the room has no questions

  Scenario: An empty question is refused
    Given a room with the participant Ana
    When Ana posts the question ""
    Then the question is refused
    And the room has no questions
