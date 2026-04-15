export const getStoredUser = () => JSON.parse(localStorage.getItem('user') || '{}');

export const ensureValidCurrentTeam = (user = getStoredUser()) => {
  if (!Array.isArray(user?.teams) || user.teams.length === 0) {
    return '';
  }

  const storedTeam = localStorage.getItem('current_team');
  const validTeam = user.teams.find((team) => team.name === storedTeam)?.name || user.teams[0].name;

  if (storedTeam !== validTeam) {
    localStorage.setItem('current_team', validTeam);
  }

  return validTeam;
};
