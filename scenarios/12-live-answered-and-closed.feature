@mvp
Feature: Live answered marks and closing
  Everyone in a room sees without reloading the page that a question was
  answered or that the room was closed.

  Scenario: An answered mark appears for everyone
    Given a room with the question "Popular?" with 2 votes and the question "Quiet?" with 0 votes
    And the presenter and the participants Ana and Ben have the room open
    When the presenter marks "Popular?" as answered
    Then within 1 second the presenter, Ana and Ben see "Popular?" shown as answered below "Quiet?" without reloading the page

  Scenario: Closing the room appears for everyone
    Given a room that the presenter and the participants Ana and Ben have open
    When the presenter closes the room
    Then within 1 second the presenter, Ana and Ben see that the room is closed without reloading the page
    And Ana and Ben cannot post a question

  Scenario: An answered mark in a closed room appears for everyone
    Given a closed room with the question "Why Go?" that the presenter and Ben have open
    When the presenter marks "Why Go?" as answered
    Then within 1 second the presenter and Ben see "Why Go?" shown as answered without reloading the page
