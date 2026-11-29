@poc
Feature: Open and join a room
  A presenter opens a room and participants join it with its short room code,
  without an account.
  # The names of people in these scenarios only tell their browsers apart.
  # The app never asks for them.

  Scenario: A presenter opens a room and gets a room code
    When a presenter opens a room
    Then the presenter sees the room code of that room
    And the room code is 6 characters long and contains only letters and digits
    And the room has no questions

  Scenario: A participant joins by typing the room code
    Given a presenter has opened a room
    When a participant types the room code of that room
    Then the participant is in that room
    And the participant was not asked for an account, a name or an e-mail address

  Scenario: A participant joins with the room code in lowercase
    # Codes are random: the steps need a code with at least one letter in it.
    Given a presenter has opened a room whose code contains a letter
    When a participant types the room code of that room in lowercase
    Then the participant is in that room

  Scenario: A code that belongs to no room is refused
    Given no room has been opened
    When a participant types the room code "NOROOM"
    Then the participant is told that the room does not exist
    And the participant is not in any room
