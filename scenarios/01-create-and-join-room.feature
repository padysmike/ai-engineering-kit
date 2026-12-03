@poc
Feature: Create and join a room
  A host creates a room for a talk and shares its code.
  Participants join the room with that code from a phone or a PC, without logging in.

  Scenario: A host creates a room and gets its code
    When the host creates a room
    Then the host is in a new room
    And the room code has 6 characters

  Scenario: A participant joins a room with its code
    Given a host has created a room
    When a participant joins the room with its code
    Then the participant is in the room
    And the room has 2 participants

  Scenario: An unknown room code is refused
    When a participant joins the room with the code "ZZZZZZ"
    Then the participant sees the message "Room not found"
