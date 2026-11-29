@mvp
Feature: Votes, reactions and answered marks in a closed room
  The votes and reactions of a closed room are frozen. The presenter can still
  mark its questions as answered.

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

  Scenario: Nobody can remove their reaction in a closed room
    Given a room with the question "Why Go?" that Ana has reacted to with 👍
    And the presenter has closed the room
    When Ana tries to remove the 👍 reaction from "Why Go?"
    Then the attempt is refused because the room is closed
    And "Why Go?" has 1 👍

  Scenario: The presenter can still mark a question as answered in a closed room
    Given a room with the question "Why Go?" that the presenter has closed
    When the presenter marks "Why Go?" as answered
    Then "Why Go?" is shown as answered
