import { Navigate, Route, Routes } from 'react-router-dom'
import AppLayout from './components/layout/AppLayout'
import { RequireAuth, RequireAuthor, RequireManager, RequireReviewer, RequireSignedOut } from './auth/guards'
import LoginPage from './page/login/LoginPage'
import RegisterPage from './page/register/RegisterPage'
import HomePage from './page/home/HomePage'
import WorksPage from './page/works/WorksPage'
import ExplorePage from './page/explore/ExplorePage'
import ProfilePage from './page/profile/ProfilePage'
import ShelfPage from './page/shelf/ShelfPage'
import NovelRankingsPage from './page/rankings/NovelRankingsPage'
import RankingsPage from './page/rankings/RankingsPage'
import SettingsPage from './page/settings/SettingsPage'
import ReviewPage from './page/review/ReviewPage'
import ReviewSubmissionPage from './page/reviewSubmission/ReviewSubmissionPage'
import ReadNovelPage from './page/read/ReadNovelPage'
import ReadChapterPage from './page/readChapter/ReadChapterPage'
import UsersPage from './page/users/UsersPage'
import BackupPage from './page/backup/BackupPage'
import AuthorProfilePage from './page/authorProfile/AuthorProfilePage'
import AuthorPage from './page/author/AuthorPage'
import NovelLayout from './page/novel/NovelLayout'
import NovelInfoPage from './page/novelInfo/NovelInfoPage'
import NovelOutlinePage from './page/novelOutline/NovelOutlinePage'
import NovelNotesPage from './page/novelNotes/NovelNotesPage'
import NovelManuscriptPage from './page/novelManuscript/NovelManuscriptPage'
import CharactersPage from './page/characters/CharactersPage'
import NovelHistoryPage from './page/novelHistory/NovelHistoryPage'
import McpPage from './page/mcp/McpPage'
import MaintenancePage from './page/maintenance/MaintenancePage'
import AnalyticsPage from './page/analytics/AnalyticsPage'
import MaintenanceMonitor from './components/maintenance/MaintenanceMonitor'
import LegalPage from './page/legal/LegalPage'

// The guards only hide what a user can't use; the backend re-checks every call.
export default function App() {
  return (
    <>
      {/* the maintenance lock status, for every page (sign-in included) */}
      <MaintenanceMonitor />
      <Routes>
        <Route path="/login" element={<RequireSignedOut><LoginPage /></RequireSignedOut>} />
        <Route path="/register" element={<RequireSignedOut><RegisterPage /></RequireSignedOut>} />
        {/* the legal pages: open to visitors and members alike */}
        <Route path="/terms" element={<LegalPage document="terms" />} />
        <Route path="/privacy" element={<LegalPage document="privacy" />} />
        <Route path="/copyright" element={<LegalPage document="copyright" />} />
        {/* every signed-in page shares the sidebar layout */}
        <Route
          element={(
            <RequireAuth>
              <AppLayout />
            </RequireAuth>
          )}
        >
          <Route path="/" element={<HomePage />} />
          <Route path="/settings" element={<SettingsPage />} />
          {/* the member's own page, from the sidebar's user block */}
          <Route path="/me" element={<ProfilePage />} />
          {/* author area: opt-in, turned on in Settings */}
          <Route path="/works" element={<RequireAuthor><WorksPage /></RequireAuthor>} />
          {/* one novel's workspace: the layout loads it and shares it with the tabs */}
          <Route path="/works/:novelId" element={<RequireAuthor><NovelLayout /></RequireAuthor>}>
            <Route index element={<Navigate to="info" replace />} />
            <Route path="info" element={<NovelInfoPage />} />
            <Route path="manuscript" element={<NovelManuscriptPage />} />
            <Route path="manuscript/:chapterId" element={<NovelManuscriptPage />} />
            <Route path="notes" element={<NovelNotesPage />} />
            <Route path="notes/:noteId" element={<NovelNotesPage />} />
            <Route path="outline" element={<NovelOutlinePage />} />
            <Route path="characters" element={<CharactersPage />} />
            <Route path="history" element={<NovelHistoryPage />} />
          </Route>
          <Route path="/author/profile" element={<RequireAuthor><AuthorProfilePage /></RequireAuthor>} />
          <Route path="/author/mcp" element={<RequireAuthor><McpPage /></RequireAuthor>} />
          {/* reader area: everyone */}
          <Route path="/explore" element={<ExplorePage />} />
          <Route path="/shelf" element={<ShelfPage />} />
          <Route path="/read/:novelId" element={<ReadNovelPage />} />
          <Route path="/read/:novelId/:chapterId" element={<ReadChapterPage />} />
          {/* an author's public page: any signed-in member */}
          <Route path="/authors/:userId" element={<AuthorPage />} />

          <Route path="/rankings" element={<Navigate to="/rankings/novels" replace />} />
          <Route path="/rankings/novels" element={<NovelRankingsPage />} />
          <Route path="/rankings/authors" element={<RankingsPage key="author" track="author" />} />
          <Route path="/rankings/readers" element={<RankingsPage key="reader" track="reader" />} />
          {/* platform: reviewers and managers; users, backup and version update are managers only */}
          <Route path="/admin/review" element={<RequireReviewer><ReviewPage /></RequireReviewer>} />
          <Route path="/admin/review/:submissionId" element={<RequireReviewer><ReviewSubmissionPage /></RequireReviewer>} />
          <Route path="/admin/users" element={<RequireManager><UsersPage /></RequireManager>} />
          <Route path="/admin/backup" element={<RequireManager><BackupPage /></RequireManager>} />
          <Route path="/admin/maintenance" element={<RequireManager><MaintenancePage /></RequireManager>} />
          <Route path="/admin/analytics" element={<RequireManager><AnalyticsPage /></RequireManager>} />
        </Route>
        <Route path="*" element={<Navigate to="/" replace />} />
      </Routes>
    </>
  )
}
