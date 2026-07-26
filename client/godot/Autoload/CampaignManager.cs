using System;
using System.Collections.Generic;
using System.Linq;
using System.Threading.Tasks;
using Godot;
using NetNode = FrontlineCommando.Network.Node;
using NetChoice = FrontlineCommando.Network.Choice;
using NetStoryAdvanceResponse = FrontlineCommando.Network.StoryAdvanceResponse;
using NetDifficulty = FrontlineCommando.Network.Difficulty;

namespace FrontlineCommando
{
    // Campaign data types
    public class CampaignState
    {
        public string NodeId { get; set; }
        public int Reputation { get; set; }
        public List<string> Alive { get; set; } = new();
        public List<string> Intel { get; set; } = new();
        public string Difficulty { get; set; } = "regular";
        public bool Ended { get; set; }
        public string Ending { get; set; }
        public NetNode CurrentNode { get; set; }
        public int ScaledTimerMs { get; set; }
        public DateTime NodeStartTime { get; set; }
    }

    public class CampaignAdvanceResponse
    {
        public CampaignState State { get; set; }
        public List<string> Events { get; set; } = new();
        public int XpAwarded { get; set; }
        public bool TimedOut { get; set; }
        public string EncounterPreset { get; set; }
        public Dictionary<string, string> PhaseDialogue { get; set; }
        public bool HasEncounter => !string.IsNullOrEmpty(EncounterPreset);
    }

    public partial class CampaignManager : Node
    {
        public CampaignState MapStoryState(Network.StoryState state)
        {
            if (state == null) return null;
            return new CampaignState
            {
                NodeId = state.NodeId,
                Reputation = state.Reputation,
                Alive = new List<string>(state.Alive ?? Array.Empty<string>()),
                Intel = new List<string>(state.Intel ?? Array.Empty<string>()),
                Difficulty = state.Difficulty ?? "regular",
                Ended = state.Ended,
                Ending = state.Ending
            };
        }

        private CampaignState _currentState;
        private NetNode _currentNode;
        private Dictionary<string, NetNode> _nodes = new();
        private List<NetChoice> _availableChoices = new();

        public CampaignState CurrentState => _currentState;
        public NetNode CurrentNode => _currentNode;
        public IReadOnlyList<NetChoice> AvailableChoices => _availableChoices;
        public IReadOnlyList<string> Acts => _nodes.Values.Select(n => n.Act).Distinct().ToList();

        public event Action<NetNode> OnNodeChanged;
        public event Action<NetChoice> OnChoiceSelected;
        public event Action<NetStoryAdvanceResponse> OnStoryAdvanced;
        public event Action<string> OnIntelCollected;
        public event Action<int> OnXpAwarded;
        public event Action<string[]> OnSquadChanged;
        public event Action<string> OnEncounterStarted;
        public event Action OnCampaignEnded;

        public override async void _Ready()
        {
            await LoadCampaignData();
        }

        private async Task LoadCampaignData()
        {
            var api = GetNode<NetworkManager>("/root/NetworkManager").Api;
            var nodeIds = await api.GetStoryNodesAsync();
            
            // Fetch full node data for each node ID
            // Node details fetched individually as needed
            foreach (var nodeId in nodeIds)
            {
                // Will be fetched on demand via LoadCurrentNode
                _nodes[nodeId] = null;
            }

            GD.Print($"[CampaignManager] Loaded {_nodes.Count} campaign nodes");
        }

        public async Task InitializeCampaign()
        {
            var api = GetNode<NetworkManager>("/root/NetworkManager").Api;
            var state = await api.GetStoryStateAsync();
            _currentState = MapStoryState(state);
            
            if (_currentState != null)
            {
                await LoadCurrentNode();
            }
        }

        public async Task RestartCampaign(string difficulty = "regular")
        {
            var api = GetNode<NetworkManager>("/root/NetworkManager").Api;
            await api.RestartCampaignAsync(difficulty);
            var state = await api.GetStoryStateAsync();
            _currentState = MapStoryState(state);
            await LoadCurrentNode();
        }

        private async Task LoadCurrentNode()
        {
            if (_currentState == null) return;

            if (_nodes.TryGetValue(_currentState.NodeId, out var node))
            {
                _currentNode = node;
            }
            else
            {
                // Fetch from server if not cached
                var api = GetNode<NetworkManager>("/root/NetworkManager").Api;
                var responseNode = await api.GetStoryNodeAsync(_currentState.NodeId);
                if (responseNode != null)
                {
                    _currentNode = responseNode;
                    _nodes[_currentNode.Id] = _currentNode;
                }
            }

            _availableChoices = (_currentNode?.Choices?.Where(c => IsChoiceAvailable(c)).ToList() ?? new List<NetChoice>()) as List<NetChoice> ?? new List<NetChoice>();
            OnNodeChanged?.Invoke(_currentNode);
        }

        private bool IsChoiceAvailable(Network.Choice choice)
        {
            if (_currentState == null) return false;
            if (choice.MinLevel > 0 && GetPlayerLevel() < choice.MinLevel) return false;
            if (choice.RequiresAliveCount > 0 && _currentState.Alive.Count < choice.RequiresAliveCount) return false;
            
            // Intel choices are only available if not already collected
            if (!string.IsNullOrEmpty(choice.IntelId))
            {
                return !_currentState.Intel.Contains(choice.IntelId);
            }

            return true;
        }

        private int GetPlayerLevel()
        {
            var playerData = GetNode<PlayerData>("/root/PlayerData");
            return playerData.Stats.Level;
        }

        public async Task<Network.StoryAdvanceResponse> ChooseAsync(string choiceId)
        {
            var api = GetNode<NetworkManager>("/root/NetworkManager").Api;
            var response = await api.AdvanceStoryAsync(choiceId);
            
            if (response != null)
            {
                _currentState = MapStoryState(response.State);
                _availableChoices = new();
                
                // Handle XP
                if (response.XpAwarded > 0)
                {
                    var playerData = GetNode<PlayerData>("/root/PlayerData");
                    playerData.AddXp(response.XpAwarded);
                    OnXpAwarded?.Invoke(response.XpAwarded);
                }

                // Handle intel
                if (response.Events != null)
                {
                    foreach (var evt in response.Events)
                    {
                        if (evt.StartsWith("INTEL SECURED"))
                        {
                            var parts = evt.Split(' ');
                            if (parts.Length >= 3)
                            {
                                var intelId = parts[2].Split('/')[0];
                                OnIntelCollected?.Invoke(intelId);
                            }
                        }
                    }
                }

                // Handle squad changes
                OnSquadChanged?.Invoke(_currentState.Alive.ToArray());

                // Check for encounter
                if (!string.IsNullOrEmpty(response.EncounterPreset))
                {
                    OnEncounterStarted?.Invoke(response.EncounterPreset);
                    
                    // Store phase dialogue for cutscene system
                    if (response.PhaseDialogue != null)
                    {
                        var cutsceneManager = GetNode<CutsceneManager>("/root/CutsceneManager");
                        // Store encounter dialogue data - would be used by cutscene system
                        GD.Print($"[CampaignManager] Encounter {response.EncounterPreset} with dialogue data");
                    }
                }

                // Check for ending
                if (_currentState.Ended)
                {
                    OnCampaignEnded?.Invoke();
                }
                else
                {
                    await LoadCurrentNode();
                }

                OnStoryAdvanced?.Invoke(response);
            }

            return response;
        }

        public Network.Node GetNode(string nodeId)
        {
            _nodes.TryGetValue(nodeId, out var node);
            return node;
        }

        public Network.Node GetNextNode(string choiceId)
        {
            if (_currentNode == null) return null;
            
            var choice = _currentNode.Choices?.FirstOrDefault(c => c.Id == choiceId);
            if (choice == null) return null;
            
            return GetNode(choice.Next);
        }

        public List<Network.Node> GetActNodes(string actName)
        {
            return _nodes.Values
                .Where(n => n.Act == actName)
                .OrderBy(n => n.Id)
                .ToList();
        }

        public int GetActProgress()
        {
            if (_currentNode == null) return 0;
            
            var actNodes = _nodes.Values.Where(n => n.Act == _currentNode.Act).ToList();
            var currentIndex = actNodes.FindIndex(n => n.Id == _currentNode.Id);
            return currentIndex >= 0 ? currentIndex + 1 : 0;
        }

        public int GetTotalActNodes()
        {
            if (_currentNode == null) return 0;
            return _nodes.Values.Count(n => n.Act == _currentNode.Act);
        }

        public Dictionary<string, int> GetIntelProgress()
        {
            var total = _nodes.Values.SelectMany(n => n.Choices ?? new List<Network.Choice>())
                .Where(c => !string.IsNullOrEmpty(c.IntelId))
                .Select(c => c.IntelId)
                .Distinct()
                .Count();

            var collected = _currentState?.Intel?.Count ?? 0;
            
            return new Dictionary<string, int>
            {
                ["collected"] = collected,
                ["total"] = total
            };
        }

        public string GetDifficulty()
        {
            return _currentState?.Difficulty ?? "regular";
        }

        public NetDifficulty GetDifficultySettings()
        {
            var diffName = GetDifficulty();
            return Network.Difficulties.All.GetValueOrDefault(diffName, Network.Difficulties.All["regular"]);
        }

        public int GetActProgress(string actName)
        {
            if (_currentNode == null) return 0;
            
            var actNodes = GetActNodes(actName);
            var currentIndex = actNodes.FindIndex(n => n.Id == _currentNode.Id);
            return currentIndex >= 0 ? currentIndex + 1 : 0;
        }

        public int GetTotalActNodes(string actName)
        {
            return _nodes.Values.Count(n => n.Act == actName);
        }
    }
}