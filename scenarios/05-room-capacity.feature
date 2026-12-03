@mvp
Feature: At most 67 people in a room
  A room holds the host and up to 66 participants, 67 people in all.

  Scenario: The 67th person can join
    Given a room with 66 people in it
    When a participant joins the room with its code
    Then the participant is in the room
    And the room has 67 participants

  Scenario: The 68th person is refused
    Given a room with 67 people in it
    When a participant joins the room with its code
    Then the participant sees the message "This room is full: 67 people are already in it"
    And the room has 67 participants
