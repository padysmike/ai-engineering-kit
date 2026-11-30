@mvp
Feature: Close a room
  The presenter closes the room. It can still be joined and read, but nobody can
  post in it.

  Scenario: The presenter closes the room
    Given a presenter has opened a room with the question "Why Go?"
    When the presenter closes the room
    Then the room is shown as closed to the presenter
    And a participant who then loads the room sees that it is closed

  Scenario: Nobody can post in a closed room
    Given a room with the question "Why Go?" that the presenter has closed
    When a participant tries to post the question "Too late?"
    Then the attempt is refused because the room is closed
    And the room does not contain "Too late?"

  Scenario: A participant joins a closed room and can only read it
    Given a room with the question "Why Go?" that the presenter has closed
    When a new participant types the room code of that room
    Then the participant is in that room
    And the participant sees the question "Why Go?"
    And the participant cannot post a question

  Scenario: A participant cannot close the room
    Given a presenter has opened a room
    When a participant without the room key tries to close the room
    Then the attempt is refused
    And a participant can still post a question
