@mvp
Feature: Data deletion
  Everything is kept only in memory. A room and everything in it is deleted
  30 days after it was opened at the latest, and a restart deletes everything.
  # 30 days cannot be waited out in a test: the tests control the server's clock.
  # A restart is tested by replacing the running server with a new one.

  Scenario: A room is gone 30 days after it was opened
    Given a room with a question that has a vote and a reaction
    When 30 days have passed since the room was opened
    And a participant types the room code of that room
    Then the participant is told that the room does not exist
    And the room's question, vote and reaction can no longer be read

  Scenario: Activity does not extend the life of a room
    Given a presenter has opened a room
    And a participant posted a question 29 days after the room was opened
    When 30 days have passed since the room was opened
    And a participant types the room code of that room
    Then the participant is told that the room does not exist

  Scenario: A restart deletes all rooms
    Given a room with the question "Will this survive?"
    When the server restarts
    And a participant types the room code of that room
    Then the participant is told that the room does not exist
