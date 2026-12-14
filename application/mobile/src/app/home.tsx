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
  const [previewWorkflow, setPreviewWorkflow] = useState<Workflow | null>(null);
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

  function closePreview() {
    setPreviewWorkflow(null);
  }

  function handleLogout() {
    clearSession();
    router.replace('/');
  }

  const previewDescription = previewWorkflow?.description?.trim();

  return (
    <SafeAreaView style={shared.screen}>
      <ScrollView contentContainerStyle={styles.container}>
        <View style={styles.header}>
          <Text style={shared.brand}>AREA</Text>
          {session ? <Text style={styles.email}>{session.user.email}</Text> : null}
        </View>

        <View style={styles.section}>
          <View style={styles.sectionHeader}>
            <View style={styles.sectionHeaderText}>
              <Text style={styles.sectionTitle}>My workflows</Text>
              <Text style={styles.hint}>Tap the workflow to see more details.</Text>
            </View>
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
              return (
                <TouchableOpacity
                  style={styles.row}
                  key={workflow.id}
                  activeOpacity={0.7}
                  accessibilityRole="button"
                  accessibilityLabel={`See details for ${workflow.name}`}
                  onPress={() => setPreviewWorkflow(workflow)}
                >
                  <View style={styles.rowHeader}>
                    <View style={styles.info}>
                      <Text style={styles.name} numberOfLines={2}>
                        {workflow.name}
                      </Text>
                    </View>
                    <TouchableOpacity
                      style={[styles.toggle, styles.toggleOff]}
                      disabled
                      accessibilityRole="button"
                      accessibilityState={{ disabled: true }}
                      accessibilityLabel="Workflow is off (not available yet)"
                    >
                      <Text style={[styles.toggleText, styles.toggleTextOff]}>Off</Text>
                    </TouchableOpacity>
                  </View>
                </TouchableOpacity>
              );
            })
          )}
        </View>

        <TouchableOpacity style={shared.back} activeOpacity={0.8} onPress={handleLogout}>
          <Text style={shared.backText}>Log out</Text>
        </TouchableOpacity>
      </ScrollView>

      <Modal
        visible={previewWorkflow !== null}
        transparent
        animationType="fade"
        onRequestClose={closePreview}
      >
        <View style={shared.overlay}>
          <TouchableOpacity
            style={styles.backdrop}
            activeOpacity={1}
            accessibilityRole="button"
            accessibilityLabel="Close preview"
            onPress={closePreview}
          />
          <View style={[shared.popup, styles.previewPopup]}>
            <View style={styles.previewHeader}>
              <Text style={shared.popupTitle} numberOfLines={2}>
                {previewWorkflow?.name ?? 'Workflow preview'}
              </Text>
              <TouchableOpacity
                hitSlop={8}
                accessibilityRole="button"
                accessibilityLabel="Close preview"
                onPress={closePreview}
              >
                <Text style={styles.closeIcon}>×</Text>
              </TouchableOpacity>
            </View>
            <ScrollView style={styles.descriptionScroll}>
              <Text style={shared.popupMessage}>
                {previewDescription
                  ? previewDescription
                  : 'No description provided for this workflow.'}
              </Text>
              <View style={styles.detailsList}>
                <Text style={styles.detailsRow}>
                  <Text style={styles.detailsLabel}>Trigger: </Text>
                  {previewWorkflow?.trigger || 'Not set'}
                </Text>
                {previewWorkflow?.condition ? (
                  <Text style={styles.detailsRow}>
                    <Text style={styles.detailsLabel}>Condition: </Text>
                    {previewWorkflow.condition}
                  </Text>
                ) : null}
                <Text style={styles.detailsRow}>
                  <Text style={styles.detailsLabel}>Reaction (true): </Text>
                  {previewWorkflow?.reaction || 'Not set'}
                </Text>
                {previewWorkflow?.reaction_false ? (
                  <Text style={styles.detailsRow}>
                    <Text style={styles.detailsLabel}>Reaction (false): </Text>
                    {previewWorkflow.reaction_false}
                  </Text>
                ) : null}
              </View>
            </ScrollView>
            <TouchableOpacity
              style={[shared.primaryButton, styles.previewCloseButton]}
              activeOpacity={0.8}
              accessibilityRole="button"
              onPress={closePreview}
            >
              <Text style={shared.primaryButtonText}>Close</Text>
            </TouchableOpacity>
          </View>
        </View>
      </Modal>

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
    gap: 12,
    marginBottom: 4,
  },
  sectionHeaderText: {
    gap: 4,
  },
  sectionTitle: {
    fontSize: 22,
    fontWeight: '700',
    color: colors.black,
  },
  hint: {
    fontSize: 12,
    color: colors.muted,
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
    gap: 12,
    paddingVertical: 12,
    paddingHorizontal: 16,
    borderWidth: 1,
    borderColor: colors.gray,
    borderRadius: 12,
  },
  rowHeader: {
    flexDirection: 'row',
    alignItems: 'center',
    justifyContent: 'space-between',
    gap: 12,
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
  backdrop: {
    ...StyleSheet.absoluteFill,
  },
  previewPopup: {
    gap: 16,
    maxHeight: '80%',
  },
  previewHeader: {
    flexDirection: 'row',
    alignItems: 'flex-start',
    justifyContent: 'space-between',
    gap: 12,
  },
  closeIcon: {
    fontSize: 28,
    lineHeight: 28,
    color: colors.muted,
  },
  descriptionScroll: {
    flexGrow: 0,
  },
  detailsList: {
    gap: 6,
    marginTop: 12,
  },
  detailsRow: {
    fontSize: 14,
    color: colors.muted,
    lineHeight: 20,
  },
  detailsLabel: {
    fontWeight: '600',
    color: colors.black,
  },
  previewCloseButton: {
    marginTop: 4,
  },
  popupButton: {
    backgroundColor: colors.black,
    borderRadius: 12,
    paddingVertical: 16,
    alignItems: 'center',
    marginTop: 8,
  },
});
