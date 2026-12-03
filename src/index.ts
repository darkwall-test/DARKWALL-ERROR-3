import 'dotenv/config';
import express from 'express';
import {
  AuditLogEvent, ActivityType, ChannelType, Client, EmbedBuilder, Events,
  GatewayIntentBits, Guild, GuildAuditLogsEntry, PermissionFlagsBits,
  REST, Routes, SlashCommandBuilder, TextChannel, VoiceChannel,
} from 'discord.js';

const token = process.env.DISCORD_TOKEN;
const ownerId = process.env.BOT_OWNER_ID;
const port = Number(process.env.PORT || 8080);
if (!token || !ownerId) throw new Error('DISCORD_TOKEN and BOT_OWNER_ID are required.');

const client = new Client({ intents: [
  GatewayIntentBits.Guilds, GatewayIntentBits.GuildMembers,
  GatewayIntentBits.GuildMessages, GatewayIntentBits.MessageContent,
  GatewayIntentBits.GuildModeration, GatewayIntentBits.GuildVoiceStates,
] });

const settings = new Map<string, { antiNuke: boolean; logChannelId?: string; statusLines: string[]; statusIndex: number; categoryStatus?: { categoryId: string; text: string } }>();
const announced = new Set<string>();
const now = () => new Date().toISOString();
const getSettings = (guildId: string) => {
  let s = settings.get(guildId);
  if (!s) { s = { antiNuke: false, statusLines: [], statusIndex: 0 }; settings.set(guildId, s); }
  return s;
};
const brand = (title: string, description: string) => new EmbedBuilder()
  .setColor(0x17191f).setAuthor({ name: '⬡ DARKWALL · SECURITY' }).setTitle(title)
  .setDescription(description).setFooter({ text: 'DARKWALL • Obsidian Aegis' }).setTimestamp();
const safeDM = async (userId: string, embed: EmbedBuilder, what: string) => {
  try { const user = await client.users.fetch(userId); await user.send({ embeds: [embed] }); }
  catch (e) { console.warn(`[DM] ${what} failed:`, e instanceof Error ? e.message : e); }
};
const ownerWelcome = (guild: Guild) => brand('⬡ Thank you for adding DARKWALL',
  `I'm now guarding **${guild.name}**. Thank you for trusting me with your server's security.\n\n` +
  `**⚙ Put my role at the top**\n1. Open Server Settings → Roles\n2. Drag DARKWALL to the top of the list\n3. Press Save Changes\n\n` +
  `**🛡 Why it matters**\nDiscord only lets me act on roles and members below my own role.\n\n` +
  `**🚀 Next**\nUse /security to enable security monitoring and /setup to configure logs.\n\n` +
  `**💬 Help**\nUse /help to see commands.`);
const ownerNotice = (guild: Guild) => brand('⚡ New server joined',
  `**Server:** ${guild.name} (${guild.id})\n**Owner:** <@${guild.ownerId}> (${guild.ownerId})\n**Members:** ${guild.memberCount}\n**Joined:** ${now()}`);

const commands = [
  new SlashCommandBuilder().setName('help').setDescription('Show DARKWALL commands'),
  new SlashCommandBuilder().setName('security_status').setDescription('Show security monitoring status'),
  new SlashCommandBuilder().setName('security').setDescription('Enable or disable anti-nuke event monitoring')
    .addStringOption(o => o.setName('mode').setDescription('Monitoring mode').setRequired(true).addChoices({name:'Enable',value:'on'},{name:'Disable',value:'off'})),
  new SlashCommandBuilder().setName('setup').setDescription('Set the security log channel')
    .addChannelOption(o => o.setName('log_channel').setDescription('Channel for security alerts').addChannelTypes(ChannelType.GuildText).setRequired(true)),
  new SlashCommandBuilder().setName('setcategory-status').setDescription('Set category status text using a category ID')
    .addStringOption(o => o.setName('category_id').setDescription('Discord category ID').setRequired(true))
    .addStringOption(o => o.setName('text').setDescription('Status text to show in the category name').setRequired(true)),
  new SlashCommandBuilder().setName('status').setDescription('Set rotating bot presence status')
    .addStringOption(o => o.setName('text').setDescription('Status text; use {servers} for server count').setRequired(true)),
  new SlashCommandBuilder().setName('dashboard').setDescription('Dashboard is coming soon'),
  new SlashCommandBuilder().setName('support').setDescription('Support server is coming soon'),
].map(c => c.toJSON());

async function registerCommands() {
  if (!client.user) return;
  const rest = new REST({ version: '10' }).setToken(token!);
  await rest.put(Routes.applicationCommands(client.user.id), { body: commands });
  console.log('[DARKWALL] Global slash commands registered');
}

client.once(Events.ClientReady, async ready => {
  console.log(`[DARKWALL] Ready as ${ready.user.tag}`);
  try { await registerCommands(); } catch (e) { console.error('[SLASH SYNC]', e); }
  ready.user.setPresence({ activities: [{ name: 'your server security', type: ActivityType.Watching }], status: 'online' });
  setInterval(() => {
    for (const s of settings.values()) {
      if (!s.statusLines.length) continue;
      const text = s.statusLines[s.statusIndex++ % s.statusLines.length]!.replaceAll('{servers}', String(client.guilds.cache.size));
      ready.user.setPresence({ activities: [{ name: text.slice(0, 128), type: ActivityType.Custom }], status: 'dnd' });
    }
  }, 30_000).unref();
});

client.on(Events.GuildCreate, async guild => {
  if (announced.has(guild.id)) return;
  announced.add(guild.id);
  await safeDM(guild.ownerId, ownerWelcome(guild), `server owner ${guild.id}`);
  if (guild.ownerId !== ownerId) await safeDM(ownerId!, ownerNotice(guild), `bot owner ${guild.id}`);
});

client.on(Events.InteractionCreate, async interaction => {
  if (!interaction.isChatInputCommand()) return;
  const guild = interaction.guild;
  const name = interaction.commandName;
  const admin = interaction.memberPermissions?.has(PermissionFlagsBits.Administrator) ?? false;
  const owner = interaction.user.id === ownerId || interaction.guild?.ownerId === interaction.user.id;
  const settingsForGuild = guild ? getSettings(guild.id) : undefined;
  try {
    if (name === 'dashboard' || name === 'support') {
      await interaction.reply({ content: '⚡ Coming Soon', ephemeral: true }); return;
    }
    if (name === 'help') {
      await interaction.reply({ embeds: [brand('DARKWALL commands', '`/security` — enable monitoring\n`/security_status` — current status\n`/setup` — configure alert channel\n`/setcategory-status` — set category status text\n`/status` — set bot presence\n`/dashboard` and `/support` — Coming Soon')], ephemeral: true }); return;
    }
    if (name === 'security_status') {
      await interaction.reply({ embeds: [brand('🛡 Security status', `Anti-Nuke monitoring: **${settingsForGuild?.antiNuke ? 'ON' : 'OFF'}**\nLog channel: ${settingsForGuild?.logChannelId ? `<#${settingsForGuild.logChannelId}>` : 'Not configured'}`)], ephemeral: true }); return;
    }
    if (name === 'security') {
      if (!admin && !owner) { await interaction.reply({ content: 'Administrator permission required.', ephemeral: true }); return; }
      settingsForGuild!.antiNuke = interaction.options.getString('mode') === 'on';
      await interaction.reply({ embeds: [brand('🛡 Security updated', `Anti-Nuke event monitoring is now **${settingsForGuild!.antiNuke ? 'ON' : 'OFF'}**.\nThis monitors destructive audit-log events and sends alerts; it does not automatically ban or kick users.`)], ephemeral: true }); return;
    }
    if (name === 'setup') {
      if (!admin && !owner) { await interaction.reply({ content: 'Administrator permission required.', ephemeral: true }); return; }
      const channel = interaction.options.getChannel('log_channel', true);
      settingsForGuild!.logChannelId = channel.id;
      await interaction.reply({ content: `Security alerts will be sent to <#${channel.id}>.`, ephemeral: true }); return;
    }
    if (name === 'setcategory-status') {
      if (!admin && !owner) { await interaction.reply({ content: 'Administrator permission required.', ephemeral: true }); return; }
      const id = interaction.options.getString('category_id', true);
      const text = interaction.options.getString('text', true).trim();
      const channel = await guild!.channels.fetch(id);
      if (!channel || channel.type !== ChannelType.GuildCategory) { await interaction.reply({ content: 'That ID is not a category in this server.', ephemeral: true }); return; }
      settingsForGuild!.categoryStatus = { categoryId: id, text };
      await channel.setName(text.slice(0, 100), 'DARKWALL category status update');
      await interaction.reply({ content: `Category status updated: **${text.slice(0, 100)}**`, ephemeral: true }); return;
    }
    if (name === 'status') {
      if (!owner) { await interaction.reply({ content: 'Bot owner or server owner only.', ephemeral: true }); return; }
      settingsForGuild!.statusLines = [interaction.options.getString('text', true)];
      settingsForGuild!.statusIndex = 0;
      await interaction.reply({ content: 'Bot presence status saved.', ephemeral: true }); return;
    }
  } catch (e) {
    console.error(`[COMMAND ${name}]`, e);
    if (interaction.deferred || interaction.replied) await interaction.followUp({ content: 'Something went wrong. Check bot logs and permissions.', ephemeral: true }).catch(() => undefined);
    else await interaction.reply({ content: 'Something went wrong. Check bot logs and permissions.', ephemeral: true }).catch(() => undefined);
  }
});

async function auditExecutor(guild: Guild, type: AuditLogEvent): Promise<string | undefined> {
  try {
    const logs = await guild.fetchAuditLogs({ type, limit: 1 });
    const entry: GuildAuditLogsEntry | undefined = logs.entries.first();
    if (!entry || Date.now() - entry.createdTimestamp > 15_000) return undefined;
    return entry.executorId ?? undefined;
  } catch (e) { console.warn('[AUDIT LOG] Unable to read logs:', e); return undefined; }
}
async function securityAlert(guild: Guild, action: string, executorId?: string) {
  const s = getSettings(guild.id);
  if (!s.antiNuke || !s.logChannelId) return;
  const channel = await guild.channels.fetch(s.logChannelId).catch(() => null);
  if (channel?.isTextBased()) await channel.send({ embeds: [brand('🛡 Anti-Nuke activity detected', `**Action:** ${action}\n**Executor:** ${executorId ? `<@${executorId}>` : 'Unknown'}\nNo automatic punishment was applied.`)] }).catch(() => undefined);
}
client.on(Events.ChannelDelete, async channel => {
  if (!channel.guild) return;
  const executor = await auditExecutor(channel.guild, AuditLogEvent.ChannelDelete);
  await securityAlert(channel.guild, `Channel deleted: ${channel.name}`, executor);
});
client.on(Events.GuildRoleDelete, async role => {
  const executor = await auditExecutor(role.guild, AuditLogEvent.RoleDelete);
  await securityAlert(role.guild, `Role deleted: ${role.name}`, executor);
});
client.on(Events.GuildBanAdd, async ban => {
  const executor = await auditExecutor(ban.guild, AuditLogEvent.MemberBanAdd);
  await securityAlert(ban.guild, `Member banned: ${ban.user.tag}`, executor);
});

const app = express();
app.get('/', (_req, res) => res.status(200).send('DARKWALL • SECURITY | ONLINE'));
app.get('/health', (_req, res) => res.status(client.isReady() ? 200 : 503).json({ status: client.isReady() ? 'ok' : 'starting', bot: 'DARKWALL', uptime: process.uptime() }));
app.listen(port, '0.0.0.0', () => console.log(`[HTTP] Health server listening on ${port}`));

process.on('unhandledRejection', reason => console.error('[UNHANDLED REJECTION]', reason));
process.on('uncaughtException', error => { console.error('[UNCAUGHT EXCEPTION]', error); process.exitCode = 1; });
client.login(token).catch(error => { console.error('[DISCORD LOGIN]', error); process.exit(1); });
