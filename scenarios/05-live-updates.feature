@mvp
Feature: Live updates
  Everyone in a room sees new questions and votes without reloading the page.

  Scenario: A new question appears for everyone
    Given a room that the presenter and the participants Ana and Ben have open
    When Ana posts the question "Is this live?"
    Then within 1 second the presenter and Ben see "Is this live?" without reloading the page

  Scenario: A vote reorders the list for everyone
    Given a room with the questions "Older?" and "Newer?", posted in that order
    And the presenter and the participants Ana and Ben have the room open
    When Ana upvotes "Newer?"
    Then within 1 second the presenter and Ben see "Newer?" with 1 vote, listed above "Older?", without reloading the page

  Scenario: A vote that is taken back disappears for everyone
    Given a room with the question "Why Go?" that Ana has upvoted
    And the presenter and Ben have the room open
    When Ana takes back the vote for "Why Go?"
    Then within 1 second the presenter and Ben see "Why Go?" with 0 votes without reloading the page

  Scenario: Updates stay in their own room
    Given two open rooms, each with a participant who has it open
    When the participant in the first room posts the question "Only for room one?"
    And 1 second passes
    Then the participant in the second room does not see "Only for room one?"
