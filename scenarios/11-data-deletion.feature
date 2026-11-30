@mvp
Feature: Data deletion
  Everything is kept only in memory. A room lives 30 days from the time it was
  opened, then it is deleted with everything in it. A restart deletes everything.
  # 30 days cannot be waited out in a test: the tests control the server's clock.
  # A restart is tested by replacing the running server with a new one.

  Scenario: A room still works 29 days after it was opened
    Given a room with the question "Still here?"
    When 29 days have passed since the room was opened
    And a participant types the room code of that room
    Then the room still exists and the participant sees the question "Still here?"
    When the participant posts the question "Day 29?"
    Then the room shows the question "Day 29?"

  Scenario: A room is gone 30 days after it was opened
    Given a room with the question "Gone soon?"
    When 30 days have passed since the room was opened
    And a participant types the room code of that room
    Then the participant is told that the room does not exist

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
