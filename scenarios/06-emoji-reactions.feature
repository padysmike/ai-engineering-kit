@mvp
Feature: Emoji reactions
  Anyone in a room reacts to a question with an emoji from the fixed set
  👍 ❤️ 😂 🤔 👏.

  Scenario: A reaction appears for everyone
    Given a room with the question "Why Go?" that the presenter, Ana and Ben have open
    When Ana reacts to "Why Go?" with 👍
    Then within 1 second the presenter and Ben see 1 👍 on "Why Go?" without reloading the page

  Scenario: A person adds each emoji only once to a question
    Given a room with the question "Why Go?"
    And Ana has reacted to "Why Go?" with 👍
    When Ana reloads the page
    And Ana tries to react to "Why Go?" with 👍 again
    Then "Why Go?" has 1 👍

  Scenario: Different emoji and different people are counted separately
    Given a room with the question "Why Go?" and the participants Ana and Ben
    When Ana reacts to "Why Go?" with 👍
    And Ana reacts to "Why Go?" with 👏
    And Ben reacts to "Why Go?" with 👍
    Then "Why Go?" has 2 👍 and 1 👏
    And "Why Go?" has 0 votes

  Scenario: An emoji outside the set is refused
    Given a room with the question "Why Go?"
    When a participant sends the reaction 💩 to "Why Go?"
    Then the reaction is refused
    And "Why Go?" has no reactions
