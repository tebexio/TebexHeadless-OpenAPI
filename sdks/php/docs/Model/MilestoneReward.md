# # MilestoneReward

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**id** | **int** |  |
**milestone_id** | **int** | The milestone this reward belongs to. |
**package_id** | **int** | The numeric ID of the rewarded package. |
**type** | **string** | What reaching the milestone gives the player:  - &#x60;free&#x60;: the package is free, once per period. - &#x60;unlocked&#x60;: the package can only be bought once the milestone is reached. - &#x60;exclusive&#x60;: the package can only be bought once the milestone is reached, and only once per period. - &#x60;discount&#x60;: a partial discount of &#x60;discount_percentage&#x60;, once per period. Can&#39;t be set up in the control panel; only returned for older rewards. |
**discount_percentage** | **float** | The discount on the package, as a percentage. 100 for &#x60;free&#x60;, the discount for &#x60;discount&#x60;, null for &#x60;unlocked&#x60; and &#x60;exclusive&#x60;. |

[[Back to Model list]](../../README.md#models) [[Back to API list]](../../README.md#endpoints) [[Back to README]](../../README.md)
