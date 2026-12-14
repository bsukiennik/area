import { useFocusEffect, useLocalSearchParams, useRouter } from 'expo-router';
import { useCallback, useState } from 'react';
import {
  ActivityIndicator,
  Modal,
  SafeAreaView,
  ScrollView,
  StyleSheet,
  Text,
  TouchableOpacity,
  View,
} from 'react-native';

import { getWorkflows } from '../lib/api';
import type { Workflow } from '../lib/api';
import { clearSession, getSession } from '../lib/auth';
import { shared } from '../styles/common';
import { colors } from '../styles/colors';

export default function Home() {
  const router = useRouter();
  const { registered } = useLocalSearchParams<{ registered?: string }>();
  const [popupVisible, setPopupVisible] = useState(registered === '1');
  const [session] = useState(getSession);
  const [workflows, setWorkflows] = useState<Workflow[]>([]);
  const [offIds, setOffIds] = useState<number[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const loadWorkflows = useCallback(async () => {
    try {
      setWorkflows(await getWorkflows());
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : 'Unable to load workflows');
    } finally {
      setLoading(false);
    }
  }, []);

  useFocusEffect(
    useCallback(() => {
      void loadWorkflows();
    }, [loadWorkflows]),
  );

  function toggleWorkflow(id: number) {
    setOffIds((current) =>
      current.includes(id) ? current.filter((value) => value !== id) : [...current, id],
    );
  }

  function handleLogout() {
    clearSession();
    router.replace('/');
  }

  return (
    <SafeAreaView style={shared.screen}>
      <ScrollView contentContainerStyle={styles.container}>
        <View style={styles.header}>
          <Text style={shared.brand}>AREA</Text>
          {session ? <Text style={styles.email}>{session.user.email}</Text> : null}
        </View>

        <View style={styles.section}>
          <View style={styles.sectionHeader}>
            <Text style={styles.sectionTitle}>My workflows</Text>
            <TouchableOpacity
              hitSlop={8}
              disabled={loading}
              onPress={() => {
                setLoading(true);
                setError(null);
                void loadWorkflows();
              }}
            >
              <Text style={styles.refresh}>{loading ? '…' : 'Refresh'}</Text>
            </TouchableOpacity>
          </View>

          {error ? <Text style={styles.error}>{error}</Text> : null}

          {loading ? (
            <ActivityIndicator color={colors.black} style={styles.spinner} />
          ) : workflows.length === 0 ? (
            <Text style={styles.empty}>No workflows yet.</Text>
          ) : (
            workflows.map((workflow) => {
              const active = !offIds.includes(workflow.id);
              return (
                <View style={styles.row} key={workflow.id}>
                  <View style={styles.info}>
                    <Text style={styles.name}>{workflow.name}</Text>
                  </View>
                  <TouchableOpacity
                    style={[styles.toggle, active ? styles.toggleOn : styles.toggleOff]}
                    activeOpacity={0.8}
                    accessibilityRole="button"
                    accessibilityLabel={active ? 'Deactivate workflow' : 'Activate workflow'}
                    onPress={() => toggleWorkflow(workflow.id)}
                  >
                    <Text style={[styles.toggleText, active ? styles.toggleTextOn : styles.toggleTextOff]}>
                      {active ? 'On' : 'Off'}
                    </Text>
                  </TouchableOpacity>
                </View>
              );
            })
          )}
        </View>

        <TouchableOpacity style={shared.back} activeOpacity={0.8} onPress={handleLogout}>
          <Text style={shared.backText}>Log out</Text>
        </TouchableOpacity>
      </ScrollView>

      <Modal
        visible={popupVisible}
        transparent
        animationType="fade"
        onRequestClose={() => setPopupVisible(false)}
      >
        <View style={shared.overlay}>
          <View style={shared.popup}>
            <Text style={shared.popupTitle}>Account created</Text>
            <Text style={shared.popupMessage}>
              Your account has been created successfully.
            </Text>
            <TouchableOpacity
              style={styles.popupButton}
              activeOpacity={0.8}
              onPress={() => setPopupVisible(false)}
            >
              <Text style={shared.primaryButtonText}>OK</Text>
            </TouchableOpacity>
          </View>
        </View>
      </Modal>
    </SafeAreaView>
  );
}

const styles = StyleSheet.create({
  container: {
    padding: 28,
    gap: 28,
    flexGrow: 1,
  },
  header: {
    alignItems: 'center',
    marginTop: 16,
  },
  email: {
    marginTop: 12,
    fontSize: 14,
    color: colors.muted,
  },
  section: {
    flex: 1,
    gap: 12,
  },
  sectionHeader: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    marginBottom: 4,
  },
  sectionTitle: {
    fontSize: 22,
    fontWeight: '700',
    color: colors.black,
  },
  refresh: {
    fontSize: 14,
    color: colors.muted,
  },
  error: {
    fontSize: 13,
    color: colors.error,
  },
  spinner: {
    marginTop: 16,
  },
  empty: {
    fontSize: 15,
    color: colors.muted,
    paddingVertical: 12,
  },
  row: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 12,
    paddingVertical: 12,
    paddingHorizontal: 16,
    borderWidth: 1,
    borderColor: colors.gray,
    borderRadius: 12,
  },
  info: {
    flex: 1,
    gap: 4,
  },
  name: {
    fontSize: 15,
    fontWeight: '600',
    color: colors.black,
  },
  details: {
    fontSize: 12,
    color: colors.muted,
  },
  toggle: {
    minWidth: 64,
    paddingVertical: 8,
    paddingHorizontal: 12,
    borderRadius: 20,
    alignItems: 'center',
    borderWidth: 1,
  },
  toggleOn: {
    backgroundColor: colors.black,
    borderColor: colors.black,
  },
  toggleOff: {
    backgroundColor: colors.white,
    borderColor: colors.gray,
  },
  toggleText: {
    fontSize: 13,
    fontWeight: '600',
  },
  toggleTextOn: {
    color: colors.white,
  },
  toggleTextOff: {
    color: colors.muted,
  },
  popupButton: {
    backgroundColor: colors.black,
    borderRadius: 12,
    paddingVertical: 16,
    alignItems: 'center',
    marginTop: 8,
  },
});
