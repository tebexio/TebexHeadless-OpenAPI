# BasketMilestoneSummary

A short summary of the basket player's Milestones progress. Only returned by `getBasket`, and only when the basket has an authenticated player and the store has an active program. Use `getMilestoneProgress` for the full detail.

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**program_id** | **int** |  | 
**point_term** | **str** |  | 
**point_balance** | **int** |  | 
**current_milestone_id** | **int** | The highest milestone at or below &#x60;point_balance&#x60;. Null if none. | 
**next_milestone_id** | **int** | The lowest milestone above &#x60;point_balance&#x60;. Null if the player has reached the highest one. | 
**points_to_next_milestone** | **int** | Points still needed to reach the next milestone. Null when &#x60;next_milestone_id&#x60; is null. | 

## Example

```python
from TebexHeadless.models.basket_milestone_summary import BasketMilestoneSummary

# TODO update the JSON string below
json = "{}"
# create an instance of BasketMilestoneSummary from a JSON string
basket_milestone_summary_instance = BasketMilestoneSummary.from_json(json)
# print the JSON string representation of the object
print(BasketMilestoneSummary.to_json())

# convert the object into a dict
basket_milestone_summary_dict = basket_milestone_summary_instance.to_dict()
# create an instance of BasketMilestoneSummary from a dict
basket_milestone_summary_from_dict = BasketMilestoneSummary.from_dict(basket_milestone_summary_dict)
```
[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)


