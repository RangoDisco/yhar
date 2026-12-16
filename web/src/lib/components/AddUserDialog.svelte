<script lang="ts">
    import * as Card from "#lib/components/ui/card/index.ts";
    import {FieldGroup, Field, FieldLabel, FieldError, FieldDescription} from "#lib/components/ui/field/index.ts";
    import * as Select from "#lib/components/ui/select/index.ts";
    import {Button} from "#lib/components/ui/button/index.ts";
    import {Input} from "#lib/components/ui/input/index.ts";
    import {Switch} from "#lib/components/ui/switch/index.ts";

    let {form} = $props();

    const roles = [
        {label: "Admin", value: "ADMIN"},
        {label: "User", value: "USER"},
    ];

    let value = $state(roles[0].value);
    let isPublic = $state(false);

</script>

<Card.Root class="w-full">
    <Card.Header>
        <Card.Title>Setup your first admin user</Card.Title>
    </Card.Header>
    <Card.Content>
        <form method="POST" id="add-user-form">
            <div class="flex flex-col gap-4">
                <FieldGroup>
                    <FieldGroup class="flex flex-row">
                        <Field>
                            <FieldLabel for="username">Username</FieldLabel>
                            <Input name="username" id="username" type="text" required value={form?.username ?? ''}/>

                            {#if form?.field === 'username'}
                                <FieldError>{form?.error}</FieldError>
                            {/if}
                        </Field>

                        <Field>
                            <FieldLabel for="password">Password</FieldLabel>
                            <Input name="password" id="password" type="password" required value={form?.password ?? ''}/>
                            {#if form?.field === 'password'}
                                <FieldError>{form?.error}</FieldError>
                            {/if}
                        </Field>
                    </FieldGroup>

                    <FieldGroup class="flex flex-row">
                        <Field>
                            <FieldLabel for="ext_ID">External ID</FieldLabel>
                            <FieldDescription>
                                Your Navidrome's ID
                            </FieldDescription>
                            <Input name="ext_ID" id="ext_ID" type="text" required
                                   value={form?.extID ?? ''}/>
                            {#if form?.field === 'ext_ID'}
                                <FieldError>{form?.error}</FieldError>
                            {/if}
                        </Field>

                        <Field>
                            <input type="hidden" name="role" value={value}/>
                            <FieldLabel for="role">Role</FieldLabel>
                            <FieldDescription>Admins can do everything.</FieldDescription>
                            <Select.Root type="single" items={roles} bind:value disabled>
                                <Select.Trigger id="role">
                                    <Select.Value placeholder="Choose role"/>
                                </Select.Trigger>
                                <Select.Content>
                                    <Select.Group>
                                        {#each roles as role (role.value)}
                                            <Select.Item value={role.value} label={role.label}>
                                                {role.label}
                                            </Select.Item>
                                        {/each}
                                    </Select.Group>
                                </Select.Content>
                            </Select.Root>
                            {#if form?.field === 'role'}
                                <FieldError>{form?.error}</FieldError>
                            {/if}
                        </Field>
                    </FieldGroup>

                    <Field>
                        <input type="hidden" name="isPublic" value={isPublic} />
                        <FieldLabel for="visibility">Public</FieldLabel>
                        <FieldDescription>
                            If enabled, your profile is visible by everyone.
                        </FieldDescription>
                        <Switch id="visibility" bind:checked={isPublic}/>
                        {#if form?.field === 'visibility'}
                            <FieldError>{form?.error}</FieldError>
                        {/if}
                    </Field>
                </FieldGroup>
            </div>
        </form>
    </Card.Content>
    <Card.Footer class="flex flex-col items-end gap-2">
        <Button type="submit" form="add-user-form">Create</Button>
        {#if form?.field === null && form?.error}
            <FieldError>{form?.error}</FieldError>
        {/if}
    </Card.Footer>
</Card.Root>
