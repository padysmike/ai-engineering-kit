@mvp
Feature: Close a room
  The presenter closes the room. Then nobody can post, vote or react.

  Scenario: Nobody can post in a closed room
    Given a room with the question "Why Go?" that the presenter has closed
    When a participant tries to post the question "Too late?"
    Then the attempt is refused because the room is closed
    And the room does not contain "Too late?"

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

  Scenario: A participant cannot close the room
    Given a presenter has opened a room
    When a participant without the room key tries to close the room
    Then the attempt is refused
    And a participant can still post a question
