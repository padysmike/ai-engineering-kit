@poc
Feature: Upvote questions
  Voting decides which questions the presenter answers first.

  Scenario: The list is sorted by votes
    Given a room with the questions "First?", "Second?" and "Third?", posted in that order
    When 1 participant upvotes "Second?"
    And 2 participants upvote "Third?"
    Then the presenter, after loading the room, sees the questions in the order "Third?", "Second?", "First?"
    And "Third?" has 2 votes

  Scenario: Questions with equal votes keep the older one first
    Given a room with the questions "Older?" and "Newer?", posted in that order
    When 1 participant upvotes "Newer?"
    And another participant upvotes "Older?"
    Then the presenter, after loading the room, sees the questions in the order "Older?", "Newer?"

  Scenario: A person cannot upvote the same question twice
    Given a room with the question "Why Go?"
    And Ana has upvoted "Why Go?"
    When Ana reloads the page
    And Ana tries to upvote "Why Go?" again
    Then "Why Go?" has 1 vote

  Scenario: A person takes a vote back
    Given a room with the questions "Older?" and "Newer?", posted in that order
    And Ana has upvoted "Newer?"
    When Ana takes back the vote for "Newer?"
    Then "Newer?" has 0 votes
    And the room shows the questions in the order "Older?", "Newer?"
