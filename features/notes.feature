Feature: Notes
  Someone keeps short notes, from the command line or through an agent over MCP.

  Scenario: A note added from the command line is in the list
    When I add the note "Groceries" with the text "eggs, milk"
    Then the list shows the note "Groceries"

  Scenario: A title over 80 characters is refused
    When I add a note whose title is 81 characters long
    Then it is refused with "the limit is 80"

  Scenario: An unknown option is a usage error, not a refusal
    When I run "add-note --no-such-flag"
    Then it exits with code 2

  Scenario: An agent adds a note over MCP, then finds it in the list
    When an agent adds the note "Groceries"
    Then the agent's list shows the note "Groceries"

  @wip
  Scenario: A deleted note leaves the list
    Given the note "Groceries"
    When I delete the note "Groceries"
    Then the list shows 0 notes

  Scenario: A text over 1000 characters is refused
    When I add a note whose text is 1001 characters long
    Then it is refused with "the limit is 1000"

  Scenario: The notes of a tag are the ones added with it
    When I add the note "Groceries" tagged "food"
    And I add the note "Taxes" tagged "admin"
    Then the notes tagged "food" are only "Groceries"

  Scenario: A note can have several tags
    When I add the note "Groceries" tagged "food" and "home"
    Then the notes tagged "home" are only "Groceries"

  Scenario: The list shows each note's tags
    When I add the note "Groceries" tagged "food"
    Then the list shows the note "Groceries" tagged "food"

  Scenario: Tags that differ only by case are one tag
    When I add the note "Groceries" tagged "Food" and "food"
    Then the list shows the note "Groceries" tagged "food"

  Scenario: A blank tag is refused
    When I add the note "Groceries" tagged " "
    Then it is refused with "the tag is empty"

  Scenario: A tag over 30 characters is refused
    When I add a note with a tag 31 characters long
    Then it is refused with "the limit is 30"

  Scenario: A note with more than 10 tags is refused
    When I add a note with 11 tags
    Then it is refused with "at most 10 tags"

  @wip
  Scenario: A pinned note is at the head of the list
    Given the note "Groceries"
    And the note "Taxes"
    When I pin the note "Groceries"
    Then the list shows "Groceries" then "Taxes"

  @wip
  Scenario: The list shows which notes are pinned
    Given the note "Groceries"
    When I pin the note "Groceries"
    Then the list shows the note "Groceries" pinned

  @wip
  Scenario: An unpinned note goes back to its place
    Given the note "Groceries"
    And the note "Taxes"
    And I pinned the note "Groceries"
    When I unpin the note "Groceries"
    Then the list shows "Taxes" then "Groceries"

  @wip
  Scenario: Pinning a note that doesn't exist is refused
    When I pin a note that doesn't exist
    Then it is refused with "there is no note with this id"

  @wip
  Scenario: Pinning with an id that isn't a note id is refused
    When I pin the note with the id "Not an id"
    Then it is refused with "a note id is lowercase letters and digits"

  @wip
  Scenario: An archived note leaves the list
    Given the note "Groceries"
    And the note "Taxes"
    When I archive the note "Groceries"
    Then the list shows only "Taxes"

  @wip
  Scenario: An archived note leaves the notes of its tag
    When I add the note "Groceries" tagged "food"
    And I add the note "Recipes" tagged "food"
    And I archive the note "Groceries"
    Then the notes tagged "food" are only "Recipes"

  @wip
  Scenario: Archiving a note that doesn't exist is refused
    When I archive the note with the id "groceries-20260101t000000"
    Then it is refused with "no note groceries-20260101t000000"

  @wip
  Scenario: Archiving with a malformed id is refused
    When I archive the note with the id "Groceries!"
    Then it is refused with "a note id is lowercase letters and digits joined by single hyphens"
