<script lang="ts">
  import { auth } from "$lib/stores/auth.svelte";
  import { toast } from "$lib/stores/toast.svelte";
  import { authApi } from "$lib/api/auth";
  import { Button } from "$lib/components/ui/button";
  import { Input } from "$lib/components/ui/input";
  import * as Card from "$lib/components/ui/card";
  import * as Avatar from "$lib/components/ui/avatar";
  import { Separator } from "$lib/components/ui/separator";
  import { Save, Loader2, User, Lock, Mail, Calendar } from "@lucide/svelte";

  let name = $state(auth.user?.name ?? "");
  let email = $state(auth.user?.email ?? "");
  let savingProfile = $state(false);

  let currentPassword = $state("");
  let newPassword = $state("");
  let confirmPassword = $state("");
  let savingPassword = $state(false);

  let passwordsMatch = $derived(
    newPassword === confirmPassword && newPassword.length > 0,
  );

  async function saveProfile() {
    savingProfile = true;
    try {
      const { user } = await authApi.updateProfile({ name, email });
      // Update auth store
      if (auth.user) {
        auth.user.name = user.name;
        auth.user.email = user.email;
      }
      toast.success("Profile updated");
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to update profile",
      );
    } finally {
      savingProfile = false;
    }
  }

  async function changePassword() {
    if (!passwordsMatch) return;
    savingPassword = true;
    try {
      await authApi.resetPassword({
        token: currentPassword,
        password: newPassword,
      });
      toast.success("Password changed");
      currentPassword = "";
      newPassword = "";
      confirmPassword = "";
    } catch (err) {
      toast.error(
        err instanceof Error ? err.message : "Failed to change password",
      );
    } finally {
      savingPassword = false;
    }
  }
</script>

<div class="mx-auto max-w-2xl space-y-6">
  <div>
    <h1 class="text-2xl font-semibold tracking-tight">Profile</h1>
    <p class="text-sm text-muted-foreground">
      Manage your account settings
    </p>
  </div>

  <!-- Avatar + identity -->
  <Card.Root>
    <Card.Content class="pt-6">
      <div class="flex items-center gap-4">
        <Avatar.Root class="size-16">
          <Avatar.Fallback class="text-xl">
            {(auth.user?.name ?? "U").charAt(0).toUpperCase()}
          </Avatar.Fallback>
        </Avatar.Root>
        <div>
          <p class="text-lg font-semibold">{auth.user?.name}</p>
          <p class="text-sm text-muted-foreground">{auth.user?.email}</p>
          <div class="mt-1 flex items-center gap-3 text-xs text-muted-foreground">
            <span class="flex items-center gap-1">
              <User class="size-3" />
              {auth.user?.role}
            </span>
            {#if auth.user?.created_at}
              <span class="flex items-center gap-1">
                <Calendar class="size-3" />
                Joined {new Date(auth.user.created_at).toLocaleDateString()}
              </span>
            {/if}
          </div>
        </div>
      </div>
    </Card.Content>
  </Card.Root>

  <!-- Edit profile -->
  <form
    onsubmit={(e) => {
      e.preventDefault();
      saveProfile();
    }}
  >
    <Card.Root>
      <Card.Header>
        <Card.Title>Personal Information</Card.Title>
        <Card.Description>
          Update your name and email address
        </Card.Description>
      </Card.Header>
      <Card.Content class="space-y-4">
        <div class="grid gap-4 sm:grid-cols-2">
          <div class="space-y-2">
            <label for="profile-name" class="text-sm font-medium">Name</label>
            <Input
              id="profile-name"
              placeholder="Your name"
              bind:value={name}
              required
            />
          </div>
          <div class="space-y-2">
            <label for="profile-email" class="text-sm font-medium">
              <div class="flex items-center gap-1.5">
                <Mail class="size-3.5" />
                Email
              </div>
            </label>
            <Input
              id="profile-email"
              type="email"
              placeholder="you@example.com"
              bind:value={email}
              required
            />
          </div>
        </div>
      </Card.Content>
      <div class="flex justify-end px-6 pb-6">
        <Button type="submit" disabled={savingProfile}>
          {#if savingProfile}
            <Loader2 class="mr-2 size-4 animate-spin" />
          {:else}
            <Save class="mr-2 size-4" />
          {/if}
          Save changes
        </Button>
      </div>
    </Card.Root>
  </form>

  <!-- Change password -->
  <form
    onsubmit={(e) => {
      e.preventDefault();
      changePassword();
    }}
  >
    <Card.Root>
      <Card.Header>
        <Card.Title>
          <div class="flex items-center gap-2">
            <Lock class="size-4" />
            Change Password
          </div>
        </Card.Title>
        <Card.Description>
          Update your password to keep your account secure
        </Card.Description>
      </Card.Header>
      <Card.Content class="space-y-4">
        <div class="space-y-2">
          <label for="current-pw" class="text-sm font-medium">
            Current password
          </label>
          <Input
            id="current-pw"
            type="password"
            placeholder="Enter current password"
            bind:value={currentPassword}
            required
          />
        </div>
        <div class="grid gap-4 sm:grid-cols-2">
          <div class="space-y-2">
            <label for="new-pw" class="text-sm font-medium">
              New password
            </label>
            <Input
              id="new-pw"
              type="password"
              placeholder="Enter new password"
              bind:value={newPassword}
              required
            />
          </div>
          <div class="space-y-2">
            <label for="confirm-pw" class="text-sm font-medium">
              Confirm password
            </label>
            <Input
              id="confirm-pw"
              type="password"
              placeholder="Confirm new password"
              bind:value={confirmPassword}
              required
            />
            {#if confirmPassword && !passwordsMatch}
              <p class="text-xs text-destructive">Passwords don't match</p>
            {/if}
          </div>
        </div>
      </Card.Content>
      <div class="flex justify-end px-6 pb-6">
        <Button
          type="submit"
          disabled={savingPassword || !passwordsMatch || !currentPassword}
        >
          {#if savingPassword}
            <Loader2 class="mr-2 size-4 animate-spin" />
          {:else}
            <Lock class="mr-2 size-4" />
          {/if}
          Change password
        </Button>
      </div>
    </Card.Root>
  </form>
</div>
