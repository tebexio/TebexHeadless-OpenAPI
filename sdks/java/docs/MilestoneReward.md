

# MilestoneReward

A package reward on a milestone.

## Properties

| Name | Type | Description | Notes |
|------------ | ------------- | ------------- | -------------|
|**id** | **Integer** |  |  |
|**milestoneId** | **Integer** | The milestone this reward belongs to. |  |
|**packageId** | **Integer** | The numeric ID of the rewarded package. |  |
|**type** | [**TypeEnum**](#TypeEnum) | What reaching the milestone gives the player:  - &#x60;free&#x60;: the package is free, once per period. - &#x60;unlocked&#x60;: the package can only be bought once the milestone is reached. - &#x60;exclusive&#x60;: the package can only be bought once the milestone is reached, and only once per period. - &#x60;discount&#x60;: a partial discount of &#x60;discount_percentage&#x60;, once per period. Can&#39;t be set up in the control panel; only returned for older rewards. |  |
|**discountPercentage** | **BigDecimal** | The discount on the package, as a percentage. 100 for &#x60;free&#x60;, the discount for &#x60;discount&#x60;, null for &#x60;unlocked&#x60; and &#x60;exclusive&#x60;. |  |



## Enum: TypeEnum

| Name | Value |
|---- | -----|
| FREE | &quot;free&quot; |
| UNLOCKED | &quot;unlocked&quot; |
| EXCLUSIVE | &quot;exclusive&quot; |
| DISCOUNT | &quot;discount&quot; |



