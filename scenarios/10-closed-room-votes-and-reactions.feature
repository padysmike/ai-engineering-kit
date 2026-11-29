@mvp
Feature: No votes or reactions in a closed room
  A closed room is read-only, so its votes and reactions no longer change.

  Scenario: Nobody can add or take back a vote in a closed room
    Given a room with the question "Why Go?" that Ana has upvoted
    And the presenter has closed the room
    When Ben tries to upvote "Why Go?"
    And Ana tries to take back the vote for "Why Go?"
    Then both attempts are refused because the room is closed
    And "Why Go?" has 1 vote

  Scenario: Nobody can react in a closed room
    Given a room with the question "Why Go?" that the presenter has closed
    When a participant tries to react to "Why Go?" with 👍
    Then the attempt is refused because the room is closed
    And "Why Go?" has no reactions
