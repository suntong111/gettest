import { App } from 'vue'

import MyForm from '@/components/my-form'
import MyTable from '@/components/my-table'
import VideoPlayer from '@/components/video-player'
import FormValues from '@/components/form-values'
import ImgDrawArea from '@/components/img-draw-area'
import AdaptivePage from '@/components/adaptive-page'
import MyDialog from '@/components/my-dialog'
import MyDescriptions from '@/components/my-descriptions'
import Player from '@/components/player'
import MyChart from '@/components/my-chart/my-chart.vue'
import NavBar from '@/components/nav-bar/nav-bar.vue'
import ScreenCard from '@/components/screen-card/screen-card.vue'

export default function registerCustomCpns(app: App) {
  app.component(MyForm.name, MyForm)
  app.component(MyTable.name, MyTable)
  app.component(VideoPlayer.name, VideoPlayer)
  app.component(FormValues.name, FormValues)
  app.component(ImgDrawArea.name, ImgDrawArea)
  app.component(AdaptivePage.name, AdaptivePage)
  app.component(MyDialog.name, MyDialog)
  app.component(MyDescriptions.name, MyDescriptions)
  app.component(Player.name, Player)
  app.component(MyChart.name, MyChart)
  app.component(NavBar.name, NavBar)
  app.component(ScreenCard.name, ScreenCard)
}
