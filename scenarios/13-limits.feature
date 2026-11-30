@mvp
Feature: Limits
  A server holds at most 100 open rooms and a room at most 500 questions, so
  that it cannot run out of memory. Closed rooms count until they expire.
  # The numbers here are the real limits. The server takes them as settings, so
  # the steps may run it with smaller ones instead of creating 500 questions.
  # These scenarios then do not prove the real numbers: a Go test must check that
  # the server's default limits are 100 rooms and 500 questions.
  # As in data deletion, the steps control the server's clock.

  Scenario: The 101st open room is refused
    Given a server with 100 open rooms, one of which is closed
    When a presenter opens one more room
    Then the presenter is refused with a message that no more rooms can be opened
    And the server still has the same 100 rooms

  Scenario: The 501st question is refused
    Given a room with 500 questions
    When a participant posts the question "One too many?"
    Then the participant is refused with a message that the room takes no more questions
    And the room still has the same 500 questions

  Scenario: An expired room frees its place
    Given a server with a room opened on day 0 and 99 rooms opened on day 1
    When 30 days have passed since day 0
    And a presenter opens one more room
    Then the presenter sees the room code of that room
