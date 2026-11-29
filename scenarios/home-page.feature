Feature: Home page
  A visitor opening the app in a browser sees whether the service is up.

  Scenario: The home page shows that the service is up
    When a visitor opens the home page
    Then the page shows the service status "ok"
