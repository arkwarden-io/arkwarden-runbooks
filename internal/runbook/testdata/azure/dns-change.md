# Change a DNS record

Save the zone, change the record in code, apply the saved plan and check the answer. The way back is the previous code.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `azurerm_dns_a_record.x`
- `azurerm_dns_zone.x`
- `azurerm_private_dns_a_record.x`
- `azurerm_private_dns_zone.x`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Clients move to the new answer as their cached one expires. A wrong record cuts them off for at least the TTL.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Create, change and delete whatever the saved plan lists; read and write the state; read the root module's resources through its providers
- Azure: `Microsoft.Network/dnsZones/read`, `Microsoft.Network/dnsZones/recordsets/read`, `Microsoft.Network/privateDnsZones/read`, `Microsoft.Network/privateDnsZones/recordsets/read`
- This machine: Reach a DNS resolver that knows the zone

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<DNS_ZONE_NAME>` | Name of the DNS zone, such as example.com. |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |
| `<RECORD_FQDN>` | Record name that clients use, with the trailing dot, such as api.example.com. |
| `<RECORD_NAME>` | Name of the record inside the zone, such as www, or @ for the zone itself. |
| `<RECORD_TYPE>` | DNS record type, such as A, AAAA or CNAME. |
| `<RESOURCE_GROUP>` | Azure resource group that holds the resource. |
| `<ZONE_BACKUP_FILE>` | File for the copy of the zone's records. |

## Steps

1. `azurerm_dns_a_record.x`: *Read.* Confirm Terraform tracks what you are about to change.

   ```sh
   terraform -chdir=envs/prod state show azurerm_dns_a_record.x
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

2. `azurerm_dns_a_record.x`: *Read.* Back up the zone to a file.

   ```sh
   az network dns zone export --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <DNS_ZONE_NAME> --file-name <ZONE_BACKUP_FILE>
   ```

   Expected: The zone file is written.

3. `azurerm_dns_a_record.x`: *Read.* Read the record as it is now.

   ```sh
   az network dns record-set list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --zone-name <DNS_ZONE_NAME> --query "[?name=='<RECORD_NAME>']"
   ```

   Expected: The record sets of that name.

4. `azurerm_dns_a_record.x`: A day before a planned change, lower the record's TTL in code and apply it, so clients pick up the new value quickly.

5. `azurerm_dns_a_record.x`: Change the record in the code. Do not change it in the console: the next apply would undo it.

6. `azurerm_dns_a_record.x`: *Read.* Plan and save the plan. Read every line: only the records you meant to change should show. A replaced record is briefly absent.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

7. `azurerm_dns_a_record.x`: *Destroy.* Apply exactly that plan.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

8. `azurerm_dns_a_record.x`: *Read.* Check the answer. Clients may hold the old value until its TTL ends.

   ```sh
   dig <RECORD_FQDN> <RECORD_TYPE> +short
   ```

   Expected: The value you expect, one per line. No output means no answer.

9. `azurerm_dns_zone.x`: *Read.* Confirm Terraform tracks what you are about to change.

   ```sh
   terraform -chdir=envs/prod state show azurerm_dns_zone.x
   ```

   Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

10. `azurerm_dns_zone.x`: *Read.* Back up the zone to a file.

    ```sh
    az network dns zone export --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <DNS_ZONE_NAME> --file-name <ZONE_BACKUP_FILE>
    ```

    Expected: The zone file is written.

11. `azurerm_dns_zone.x`: *Read.* Read the record as it is now.

    ```sh
    az network dns record-set list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --zone-name <DNS_ZONE_NAME> --query "[?name=='<RECORD_NAME>']"
    ```

    Expected: The record sets of that name.

12. `azurerm_dns_zone.x`: A day before a planned change, lower the record's TTL in code and apply it, so clients pick up the new value quickly.

13. `azurerm_dns_zone.x`: Change the record in the code. Do not change it in the console: the next apply would undo it.

14. `azurerm_dns_zone.x`: *Read.* Plan and save the plan. Read every line: only the records you meant to change should show. A replaced record is briefly absent.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

15. `azurerm_dns_zone.x`: *Destroy.* Apply exactly that plan.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

16. `azurerm_dns_zone.x`: *Read.* Check the answer. Clients may hold the old value until its TTL ends.

    ```sh
    dig <RECORD_FQDN> <RECORD_TYPE> +short
    ```

    Expected: The value you expect, one per line. No output means no answer.

17. `azurerm_private_dns_a_record.x`: *Read.* Confirm Terraform tracks what you are about to change.

    ```sh
    terraform -chdir=envs/prod state show azurerm_private_dns_a_record.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

18. `azurerm_private_dns_a_record.x`: *Read.* Back up the zone to a file.

    ```sh
    az network private-dns zone export --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <DNS_ZONE_NAME> --file-name <ZONE_BACKUP_FILE>
    ```

    Expected: The zone file is written.

19. `azurerm_private_dns_a_record.x`: *Read.* Read the record as it is now.

    ```sh
    az network private-dns record-set list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --zone-name <DNS_ZONE_NAME> --query "[?name=='<RECORD_NAME>']"
    ```

    Expected: The record sets of that name.

20. `azurerm_private_dns_a_record.x`: A day before a planned change, lower the record's TTL in code and apply it, so clients pick up the new value quickly.

21. `azurerm_private_dns_a_record.x`: Change the record in the code. Do not change it in the console: the next apply would undo it.

22. `azurerm_private_dns_a_record.x`: *Read.* Plan and save the plan. Read every line: only the records you meant to change should show. A replaced record is briefly absent.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

23. `azurerm_private_dns_a_record.x`: *Destroy.* Apply exactly that plan.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

24. `azurerm_private_dns_a_record.x`: *Read.* Check the answer from a machine inside a linked network: a private zone does not resolve outside it.

    ```sh
    dig <RECORD_FQDN> <RECORD_TYPE> +short
    ```

    Expected: The value you expect, one per line. No output means no answer.

25. `azurerm_private_dns_zone.x`: *Read.* Confirm Terraform tracks what you are about to change.

    ```sh
    terraform -chdir=envs/prod state show azurerm_private_dns_zone.x
    ```

    Expected: The resource's recorded attributes are printed. "No instance found" means the address or root is wrong: stop.

26. `azurerm_private_dns_zone.x`: *Read.* Back up the zone to a file.

    ```sh
    az network private-dns zone export --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --name <DNS_ZONE_NAME> --file-name <ZONE_BACKUP_FILE>
    ```

    Expected: The zone file is written.

27. `azurerm_private_dns_zone.x`: *Read.* Read the record as it is now.

    ```sh
    az network private-dns record-set list --subscription 00000000-0000-0000-0000-000000000001 --resource-group <RESOURCE_GROUP> --zone-name <DNS_ZONE_NAME> --query "[?name=='<RECORD_NAME>']"
    ```

    Expected: The record sets of that name.

28. `azurerm_private_dns_zone.x`: A day before a planned change, lower the record's TTL in code and apply it, so clients pick up the new value quickly.

29. `azurerm_private_dns_zone.x`: Change the record in the code. Do not change it in the console: the next apply would undo it.

30. `azurerm_private_dns_zone.x`: *Read.* Plan and save the plan. Read every line: only the records you meant to change should show. A replaced record is briefly absent.

    ```sh
    terraform -chdir=envs/prod plan -out=<PLAN_FILE>
    ```

    Expected: The plan ends without an error and names the file it was saved to.

31. `azurerm_private_dns_zone.x`: *Destroy.* Apply exactly that plan.

    ```sh
    terraform -chdir=envs/prod apply <PLAN_FILE>
    ```

    Expected: The apply ends with "Apply complete", with the counts the plan showed.

32. `azurerm_private_dns_zone.x`: *Read.* Check the answer from a machine inside a linked network: a private zone does not resolve outside it.

    ```sh
    dig <RECORD_FQDN> <RECORD_TYPE> +short
    ```

    Expected: The value you expect, one per line. No output means no answer.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `azurerm_dns_a_record.x`: *Read.* Revert the code change and plan again.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

2. `azurerm_dns_a_record.x`: *Destroy.* Apply exactly that plan, which restores the old value, then run the check again.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

3. `azurerm_dns_zone.x`: *Read.* Revert the code change and plan again.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

4. `azurerm_dns_zone.x`: *Destroy.* Apply exactly that plan, which restores the old value, then run the check again.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

5. `azurerm_private_dns_a_record.x`: *Read.* Revert the code change and plan again.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

6. `azurerm_private_dns_a_record.x`: *Destroy.* Apply exactly that plan, which restores the old value, then run the check again.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.

7. `azurerm_private_dns_zone.x`: *Read.* Revert the code change and plan again.

   ```sh
   terraform -chdir=envs/prod plan -out=<PLAN_FILE>
   ```

   Expected: The plan ends without an error and names the file it was saved to.

8. `azurerm_private_dns_zone.x`: *Destroy.* Apply exactly that plan, which restores the old value, then run the check again.

   ```sh
   terraform -chdir=envs/prod apply <PLAN_FILE>
   ```

   Expected: The apply ends with "Apply complete", with the counts the plan showed.
