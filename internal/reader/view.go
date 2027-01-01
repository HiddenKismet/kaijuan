package reader

import (
	"fmt"
	"path/filepath"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	peletheme "github.com/imuxin/pele-go/theme"
	"github.com/imuxin/pele-go/token"
	peleui "github.com/imuxin/pele-go/ui"

	"mdreader/internal/doc"
	"mdreader/internal/mathtex"
	"mdreader/internal/mdview"
	"mdreader/internal/theme"
)

func (r *Reader) View() {
	c := ui.Current()
	r.post = c.Post
	r.viewW.Set(c.Size().Get().Width)
	r.navWidth(c.Size().Get().Width)
	r.bindShortcuts()
	r.watchAppearance()
	r.armWatch()
	ui.Watch(r.finding.Get, func(open, _ bool) {
		if open {
			ui.Current().After(0, func() {
				if r.findInput != nil {
					r.findInput.Focus()
				}
			})
			return
		}
		r.query.Set("")
		r.match.Set(0)
		if r.docView.Valid() {
			r.docView.Focus()
		}
	})
	ui.Effect(func() {
		spec := r.spec()
		c.SetTheme(spec.UI)
		r.retitle()
		r.applyChrome()
	})
	ui.OnCleanup(r.Close)

	ui.Column().
		Style(s.Width(s.Fill), s.Height(s.Fill)).
		OnFileDrop(func(files []string) {
			for _, path := range files {
				if isDir(path) || isMarkdown(path) {
					r.Open(path, false)
					return
				}
			}
		}).
		OnScroll(func(ev ui.ScrollEvent) bool {
			if r.viewerTakesScroll(ev) {
				return true
			}
			if ev.Mods&ui.Cmd == 0 && ev.Mods&ui.Ctrl == 0 {
				return false
			}
			_, dy := ev.Distance()
			if dy < 0 {
				r.ZoomIn()
			} else if dy > 0 {
				r.ZoomOut()
			}
			return true
		}).
		ContextMenu(func(m *ui.Menu) {
			m.EditItems()
			m.Separator()
			r.fillDocMenu(m, r.docSelection())
		}).
		Children(func() {
			r.titleBar()
			r.tabBar()
			ui.Show(r.finding, func() {
				ui.Overlay(func() {
					r.findPane()
				})
			})
			r.searchOverlay()
			ui.Show(r.zoomHUD, func() {
				ui.Overlay(func() {
					ui.Text(func() string {
						return fmt.Sprintf("%d\u00a0%%", int(r.zoom.Get()*100+0.5))
					}).Style(s.Position(s.Absolute), s.Dynamic(func() s.Attr { return s.Top(r.chromeBottom() + 8) }), s.Right(18), s.Padding(4, 8), s.Radius(8),
						s.Background(s.Palette.Surface), s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted),
						s.FontFeatures("tnum"), s.LineHeight(1.35))
				})
			})
			ui.Show(r.leftOverlay, func() {
				ui.Overlay(func() {
					ui.Box().Style(s.Position(s.Absolute), s.Dynamic(r.overlayTop), s.Left(0), s.Right(0), s.Bottom(0)).
						OnClick(func() { r.leftOver.Set(false) })
					ui.Row().Style(s.Position(s.Absolute), s.Dynamic(r.overlayTop), s.Left(0), s.Bottom(0), s.Width(240)).Children(func() {
						r.filesPane()
					})
				})
			})
			ui.Show(r.rightOverlay, func() {
				ui.Overlay(func() {
					ui.Box().Style(s.Position(s.Absolute), s.Dynamic(r.overlayTop), s.Left(0), s.Right(0), s.Bottom(0)).
						OnClick(func() { r.rightOver.Set(false) })
					ui.Row().Style(s.Position(s.Absolute), s.Dynamic(r.overlayTop), s.Right(0), s.Bottom(0), s.Width(260)).Children(func() {
						r.sidePane()
					})
				})
			})
			ui.Dialog(r.help, r.helpPane)
			r.editDialogs()
			r.viewerLayer()
			ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch)).Children(func() {
				ui.Show(r.showLeft, r.filesPane)
				ui.Show(r.showLeft, func() {
					ui.Box().Style(s.Width(1), s.Background(s.Palette.Border), s.NoShrink(true))
				})
				ui.Dynamic(func() { _ = r.editPaneGen(); r.bindEdit(); r.documentPane() })
				ui.Show(r.showRight, func() {
					ui.Box().Style(s.Width(1), s.Background(s.Palette.Border), s.NoShrink(true))
				})
				ui.Show(r.showRight, r.sidePane)
			})
			ui.Show(func() bool { return r.errText.Get() != "" }, r.statusBar)
		})
}

func (r *Reader) showLeft() bool {
	if r.sidebarsHidden() {
		return false
	}
	if !r.left.Get() {
		return false
	}
	return ui.Current().Size().Get().Width >= 720
}

func (r *Reader) showRight() bool {
	if r.sidebarsHidden() {
		return false
	}
	if !r.right.Get() {
		return false
	}
	return ui.Current().Size().Get().Width >= 960
}

func (r *Reader) leftOverlay() bool {
	if r.sidebarsHidden() {
		return false
	}
	return r.leftOver.Get() && ui.Current().Size().Get().Width < 720
}

func (r *Reader) rightOverlay() bool {
	if r.sidebarsHidden() {
		return false
	}
	return r.rightOver.Get() && ui.Current().Size().Get().Width < 960
}

func (r *Reader) titleBar() {
	c := ui.Current()
	bar := c.TitleBar()
	ui.Row().DragWindow().Style(s.Dynamic(func() s.Attr {
		b := bar.Get()
		h := b.Height
		if h < 36 {
			h = 36
		}
		return s.Of(
			s.Height(h), s.Padding(0, b.Right+8, 0, b.Left+8), s.Align(s.Center), s.Gap(2),
			s.Background(s.Palette.Surface), s.NoShrink(true),
		)
	})).Children(func() {
		ui.Box().
			Style(s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
				s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
			Menu(func(m *ui.Menu) { r.fillMenu(m) }).
			Label("菜单").Tooltip("菜单").
			Children(func() { ui.Icon(iconMenu).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted)) })
		r.iconButton("后退", "后退", r.Back, iconBack, func() bool {
			_ = r.nav.Get()
			return r.history.CanBack()
		})
		r.iconButton("前进", "前进", r.Forward, iconForward, func() bool {
			_ = r.nav.Get()
			return r.history.CanForward()
		})
		r.iconButton("文件列表", "文件列表", r.ToggleLeft, iconPanelLeft, func() bool { return true })
		ui.Row().Style(s.Grow(1), s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
			ui.Icon(iconFile).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
			ui.Text(r.titleText).Style(s.FontSize(theme.SizeUI), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.SingleLine(true), s.LineHeight(1.35))
		})
		r.modeSwitch()
		r.themeSwitch()
		r.iconButton("大纲", "大纲", r.ToggleRight, iconPanelRight, func() bool { return true })
	})
}

func (r *Reader) modeSwitch() {
	chip := func(label string, want Mode, click func()) {
		ui.Text(label).
			Style(s.FontSize(theme.SizeCaption), s.LineHeight(1.35), s.Padding(4, 8), s.Radius(6), s.Cursor(s.CursorPointer),
				s.Dynamic(func() s.Attr {
					_ = r.editPaneGen()
					if r.Mode() == want {
						return s.Of(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text))
					}
					return s.TextColor(s.Palette.TextMuted)
				}),
				s.Hover(s.Background(s.Palette.SurfaceHover))).
			OnClick(click).
			Label(label)
	}
	ui.Row().Style(s.Align(s.Center), s.Gap(2), s.Padding(2), s.Radius(8), s.Background(s.Palette.Surface)).Children(func() {
		chip("只读", ModeRead, r.ShowRead)
		chip("编辑", ModeEdit, r.ShowEdit)
	})
}

func (r *Reader) themeSwitch() {
	ui.Box().
		Style(s.Height(28), s.Padding(0, 8), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
		Menu(func(m *ui.Menu) {
			if r.look == nil {
				r.loadAppearance(r.theme.Peek())
			}
			pref := themePrefLight
			if r.look != nil {
				pref = r.look.pref
			}
			m.Item("浅色主题").Checked(pref == themePrefLight).OnClick(func() { r.setThemePref(themePrefLight) })
			m.Item("深色主题").Checked(pref == themePrefDark).OnClick(func() { r.setThemePref(themePrefDark) })
			m.Item("跟随系统").Checked(pref == themePrefSystem).OnClick(func() { r.setThemePref(themePrefSystem) })
			m.Separator()
			m.Item("正文铺满窗口").Checked(r.look != nil && r.look.wide.Peek()).OnClick(r.ToggleFullWidth)
		}).
		Label("主题").
		Tooltip("主题").
		Children(func() {
			ui.Text("主题").Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
		})
}

func documentPad() float32 {
	if ui.Current().Size().Get().Width < 800 {
		return 16
	}
	return 48
}

func (r *Reader) iconButton(label, tip string, click func(), icon *ui.SVG, enabled func() bool) {
	ui.Box().
		Style(s.Width(28), s.Height(28), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
			s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion(),
			s.Dynamic(func() s.Attr {
				if enabled != nil && !enabled() {
					return s.Opacity(0.35)
				}
				return s.Opacity(1)
			})).
		OnClick(func() {
			if enabled != nil && !enabled() {
				return
			}
			click()
		}).
		Label(label).
		Tooltip(tip).
		Children(func() {
			ui.Icon(icon).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
		})
}

func (r *Reader) fillMenu(m *ui.Menu) {
	byID := map[string]Command{}
	for _, c := range r.commands() {
		byID[c.ID] = c
	}
	item := func(id string) {
		c := byID[id]
		m.Item(c.Label).Trailing(c.Shortcut).OnClick(c.Run)
	}
	r.fillEditMenu(m)
	item("open")
	item("open-folder")
	r.fillTabMenu(m)
	r.fillExportMenu(m)
	m.Item("关联 Markdown 文件").OnClick(r.AssociateMarkdown)
	item("default-apps")
	r.recentMenu(m)
	if len(r.recent.Peek()) > 0 {
		m.Item("清除最近文件").OnClick(r.ClearRecent)
	}
	m.Separator()
	item("find")
	r.fillMarkMenu(m)
	r.searchMenu(m)
	m.Separator()
	item("left")
	item("right")
	item("theme")
	r.fillAppearanceMenu(m)
	item("zoom-in")
	item("zoom-out")
	item("zoom-reset")
	m.Separator()
	back := byID["back"]
	m.Item(back.Label).Trailing(back.Shortcut).Disabled(!r.history.CanBack()).OnClick(back.Run)
	fwd := byID["forward"]
	m.Item(fwd.Label).Trailing(fwd.Shortcut).Disabled(!r.history.CanForward()).OnClick(fwd.Run)
	m.Separator()
	item("help")
	r.fillFilesMenu(m)
}

func (r *Reader) helpPane(panel ui.Element) {
	cmds := r.commands()
	mid := (len(cmds) + 1) / 2
	panel.Style(s.Padding(16, 18), s.Gap(16), s.MinWidth(420))
	ui.Text("快捷键").Style(s.FontWeight(s.Bold), s.FontSize(theme.SizeDialog), s.LineHeight(1.35))
	ui.Row().Style(s.Gap(32), s.Align(s.Start)).Children(func() {
		r.helpColumn(cmds[:mid])
		r.helpColumn(cmds[mid:])
	})
}

func (r *Reader) helpColumn(cmds []Command) {
	ui.Column().Style(s.Gap(10), s.MinWidth(200)).Children(func() {
		for _, cmd := range cmds {
			c := cmd
			ui.Row().Style(s.Gap(16), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Text(c.Label).Style(s.FontSize(theme.SizeUI), s.Grow(1), s.LineHeight(1.35))
				if c.Shortcut != "" {
					ui.Text(c.Shortcut).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(theme.SizeCaption),
						s.Padding(2, 6), s.Radius(4), s.Background(s.Palette.SurfaceHover), s.LineHeight(1.35), s.NoShrink(true))
				}
			})
		}
	})
}

func (r *Reader) sidePane() {
	ui.Column().Style(s.Width(260), s.MinHeight(0), s.Dynamic(func() s.Attr {
		return s.Background(theme.Of(theme.Parse(r.theme.Get())).Sidebar)
	}), panelMotion(), s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true))).Children(func() {
		r.sideTabs()
		r.sideBody()
	})
}

func (r *Reader) tabButton(label string, icon *ui.SVG, info bool) {
	ui.Box().
		Style(s.Padding(4, 10), s.Radius(6), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
			if r.infoTab.Get() == info && !r.marksTabOn() {
				return s.Background(theme.Of(theme.Parse(r.theme.Get())).Selected)
			}
			return s.Background(s.Transparent)
		}), s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
		OnClick(func() { r.pickInfoTab(info) }).
		Label(label).
		Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.Icon(icon).Style(s.Width(12), s.Height(12), s.NoShrink(true), s.Dynamic(func() s.Attr {
					if r.infoTab.Get() == info && !r.marksTabOn() {
						return s.TextColor(theme.Of(theme.Parse(r.theme.Get())).Text)
					}
					return s.TextColor(s.Palette.TextMuted)
				}))
				ui.Text(label).Style(s.FontSize(theme.SizeCaption), s.LineHeight(1.35), s.Dynamic(func() s.Attr {
					if r.infoTab.Get() == info && !r.marksTabOn() {
						return s.TextColor(theme.Of(theme.Parse(r.theme.Get())).Text)
					}
					return s.TextColor(s.Palette.TextMuted)
				}))
			})
		})
}

func (r *Reader) infoPane() {
	ui.Column().Style(s.Padding(12, 14), s.Gap(20), s.Grow(1)).Children(func() {
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("名称").Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
			ui.Text(func() string {
				if p := r.path.Get(); p != "" {
					return filepath.Base(p)
				}
				return "欢迎"
			}).Style(s.FontSize(theme.SizeUI), s.FontWeight(s.Bold), s.LineHeight(1.35))
		})
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("目录").Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
			ui.Text(func() string {
				if d := r.meta.Get().Dir; d != "" && r.path.Get() != "" {
					return d
				}
				return "未打开文件"
			}).Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
		})
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("创建时间").Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
			ui.Text(func() string {
				return doc.FormatTime(r.meta.Get().Created)
			}).Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.LineHeight(1.35))
		})
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("修改时间").Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
			ui.Text(func() string {
				return doc.FormatTime(r.meta.Get().Modified)
			}).Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.LineHeight(1.35))
		})
		ui.Column().Style(s.Gap(4)).Children(func() {
			ui.Text("大小").Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
			ui.Text(func() string {
				if r.path.Get() == "" {
					return ""
				}
				return doc.FormatSize(r.meta.Get().Size)
			}).Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.FontFeatures("tnum"), s.LineHeight(1.35))
		})
		ui.Row().Style(s.Gap(16)).Children(func() {
			r.stat("词", func() string { return fmt.Sprintf("%d", r.words.Get()) })
			r.stat("字符", func() string { return fmt.Sprintf("%d", doc.CharCount(r.source.Get())) })
			r.stat("标题", func() string { return fmt.Sprintf("%d", len(r.heads.Get())) })
		})
		r.backlinksPane()
	})
}

func (r *Reader) stat(label string, value func() string) {
	ui.Column().Style(s.Gap(4)).Children(func() {
		ui.Text(value).Style(s.FontSize(theme.SizeStat), s.FontWeight(s.Bold), s.FontFeatures("tnum"), s.LineHeight(1.35))
		ui.Text(label).Style(s.FontSize(theme.SizeCaption), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
	})
}

func (r *Reader) outlinePane() {
	ui.ScrollView().Style(s.Grow(1), s.Padding(4, 8), s.Gap(1)).Children(func() {
		ui.For(func() []mdview.Heading {
			_ = r.foldGen.Get()
			return r.visibleHeads()
		}, func(h mdview.Heading) string {
			_ = r.foldGen.Get()
			folded := "0"
			if r.folded[h.Anchor] {
				folded = "1"
			}
			return fmt.Sprintf("%d:%s:%s", h.Index, h.Anchor, folded)
		}, func(h mdview.Heading) {
			r.outlineRow(h)
		})
	})
}

func (r *Reader) visibleHeads() []mdview.Heading {
	heads := r.heads.Get()
	var out []mdview.Heading
	hideBelow := 0
	for _, h := range heads {
		if hideBelow > 0 && h.Level > hideBelow {
			continue
		}
		hideBelow = 0
		out = append(out, h)
		if r.folded[h.Anchor] {
			hideBelow = h.Level
		}
	}
	return out
}

func (r *Reader) syncOutline() {
	if r.md == nil || r.liveEditor() {
		return
	}
	heads := r.md.Headings()
	r.indexHeads(heads)
	r.heads.Set(heads)
	r.trackSection()
}

func (r *Reader) indexHeads(heads []mdview.Heading) {
	r.headKids = map[int]bool{}
	r.headMin = 6
	for i, h := range heads {
		if h.Level < r.headMin {
			r.headMin = h.Level
		}
		if i+1 < len(heads) && heads[i+1].Level > h.Level {
			r.headKids[h.Index] = true
		}
	}
	if r.headMin < 1 {
		r.headMin = 1
	}
}

func (r *Reader) hasKids(h mdview.Heading) bool {
	return r.headKids[h.Index]
}

func (r *Reader) outlineRow(h mdview.Heading) {
	indent := r.headingIndent(h)
	ui.Box().
		Style(s.Width(s.Fill), s.Padding(5, 8, 5, indent), s.Radius(6), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
			spec := theme.Of(theme.Parse(r.theme.Get()))
			if r.section.Get() == h.Anchor {
				return s.Background(spec.Hover)
			}
			return s.Background(s.Transparent)
		}), s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
		OnClick(func() {
			r.jumpOutline(h.Anchor)
		}).
		Label(h.Text).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4)).Children(func() {
				if r.hasKids(h) {
					ui.Box().Style(s.Width(16), s.Height(22), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.NoShrink(true)).
						OnClick(func() {
							r.folded[h.Anchor] = !r.folded[h.Anchor]
							r.foldGen.Update(func(n int) int { return n + 1 })
						}).
						Label("折叠 " + h.Text).
						Children(func() {
							icon := iconChevronDn
							if r.folded[h.Anchor] {
								icon = iconChevron
							}
							ui.Icon(icon).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted))
						})
				} else {
					ui.Box().Style(s.Width(16), s.Height(22), s.NoShrink(true))
				}
				ui.Text(h.Text).Style(s.FontSize(theme.SizeUI), s.SingleLine(true), s.Width(s.Fill), s.LineHeight(1.35), s.Dynamic(func() s.Attr {
					spec := theme.Of(theme.Parse(r.theme.Get()))
					if r.section.Get() == h.Anchor {
						return s.Of(s.TextColor(spec.Text), s.FontWeight(s.Bold))
					}
					return s.TextColor(spec.Text)
				}))
			})
		})
}

func (r *Reader) headingIndent(h mdview.Heading) float32 {
	min := r.headMin
	if min < 1 {
		min = 1
	}
	return 4 + float32(h.Level-min)*12
}

func (r *Reader) filesPane() {
	ui.Show(r.searchFolderOn, r.searchFolderPane, r.fileTreePane)
}

func (r *Reader) fileTreePane() {
	ui.Column().Style(s.Width(240), s.MinHeight(0), s.Dynamic(func() s.Attr {
		return s.Background(theme.Of(theme.Parse(r.theme.Get())).Sidebar)
	}), panelMotion(), s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true))).Children(func() {
		ui.Row().Style(s.Padding(8, 10), s.Align(s.Center), s.Gap(6), s.NoShrink(true)).Children(func() {
			ui.Text(func() string {
				_ = r.files.Get()
				if r.rootDir != "" {
					return filepath.Base(r.rootDir)
				}
				return "文件"
			}).Style(s.FontSize(theme.SizePanel), s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true), s.LineHeight(1.35))
			r.filesSortButton()
		})
		ui.ScrollView().Style(s.Grow(1), s.Padding(4, 8), s.Gap(1)).Children(func() {
			ui.Show(func() bool { return len(r.files.Get()) == 0 }, func() {
				ui.Text("打开文件或文件夹后，这里列出目录。").
					Style(s.Padding(8), s.FontSize(theme.SizeUI), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4))
			})
			ui.For(r.files, func(f FileEntry) string {
				flag := "0"
				if f.Expanded {
					flag = "1"
				}
				if f.Current {
					flag += "c"
				}
				return f.Path + ":" + flag
			}, func(f FileEntry) {
				r.fileRow(f)
			})
		})
		ui.Column().Style(s.NoShrink(true), s.Padding(0, 0, 8, 0)).Children(func() {
			r.sidebarAction("打开文件", iconFile, r.OpenDialog)
			r.sidebarAction("打开文件夹", iconFolder, r.OpenFolderDialog)
		})
	})
}

func (r *Reader) sidebarAction(label string, icon *ui.SVG, click func()) {
	ui.Box().Style(s.Margin(8, 8, 0, 8), s.Padding(6, 8), s.Radius(6), s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
		OnClick(click).
		Label(label).
		Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
				ui.Text(label).Style(s.FontSize(theme.SizeUI), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.35))
			})
		})
}

func (r *Reader) recentMenu(m *ui.Menu) {
	recent := r.recent.Peek()
	if len(recent) == 0 {
		return
	}
	m.Submenu("最近打开", func(sub *ui.Menu) {
		for _, p := range recent {
			path := p
			sub.Item(RecentLabel(path, recent)).OnClick(func() { r.openFileFromUI(path) })
		}
	})
}

func (r *Reader) recentRow(path string) {
	name := RecentLabel(path, r.recent.Peek())
	ui.Box().
		Style(s.Width(s.Fill), s.Padding(5, 8), s.Radius(6), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
			if samePath(path, r.path.Get()) {
				return s.Background(theme.Of(theme.Parse(r.theme.Get())).Selected)
			}
			return s.Background(s.Transparent)
		}), s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
		OnClick(func() { r.openFileFromUI(path) }).
		OnPointer(r.filePointer(path)).
		ContextMenu(func(m *ui.Menu) { r.fileMenu(m, path, false) }).
		Label(name).
		Tooltip(path).
		Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Width(s.Fill)).Children(func() {
				ui.Icon(iconFile).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
				ui.Text(name).Style(s.FontSize(theme.SizeUI), s.SingleLine(true), s.Width(s.Fill), s.LineHeight(1.35), s.TextColor(theme.Of(theme.Parse(r.theme.Get())).Text))
			})
		})
}

func (r *Reader) fileRow(f FileEntry) {
	indent := 8 + float32(f.Depth)*12
	ui.Box().
		Style(s.Width(s.Fill), s.Padding(5, 8, 5, indent), s.Radius(6), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
			if f.Current {
				return s.Background(theme.Of(theme.Parse(r.theme.Get())).Selected)
			}
			return s.Background(s.Transparent)
		}), s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
		OnClick(func() {
			if f.Dir {
				r.toggleDir(f.Path)
				return
			}
			r.openFileFromUI(f.Path)
		}).
		OnPointer(r.filePointer(f.Path)).
		ContextMenu(func(m *ui.Menu) {
			r.fileMenu(m, f.Path, f.Dir)
			if !f.Dir {
				m.Separator()
			}
			r.fillFileRowMenu(m, f)
		}).
		Label(f.Name).
		Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Width(s.Fill)).Children(func() {
				if f.Dir {
					icon := iconChevron
					if f.Expanded {
						icon = iconChevronDn
					}
					ui.Icon(icon).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
				} else {
					ui.Box().Style(s.Width(12), s.Height(12), s.NoShrink(true))
				}
				icon := iconFile
				if f.Dir {
					icon = iconFolder
				}
				ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
				ui.Text(f.Name).Style(s.FontSize(theme.SizeUI), s.SingleLine(true), s.Width(s.Fill), s.LineHeight(1.35), s.Dynamic(func() s.Attr {
					spec := theme.Of(theme.Parse(r.theme.Get()))
					if f.Current {
						return s.TextColor(spec.Text)
					}
					if f.Dir {
						return s.TextColor(spec.Muted)
					}
					return s.TextColor(spec.Text)
				}))
			})
		})
}

func (r *Reader) sideRow(label string, dir, current bool, indent float32, selected func() bool, click func(), outline bool) {
	ui.Box().
		Style(s.Width(s.Fill), s.Padding(5, 8, 5, indent), s.Radius(6), s.Cursor(s.CursorPointer), s.Dynamic(func() s.Attr {
			spec := theme.Of(theme.Parse(r.theme.Get()))
			if selected() || current {
				return s.Background(spec.Hover)
			}
			return s.Background(s.Transparent)
		}), s.Hover(s.Background(s.Palette.SurfaceHover)), hoverMotion()).
		OnClick(click).
		Label(label).
		Children(func() {
			ui.Text(label).Style(s.FontSize(theme.SizeUI), s.SingleLine(true), s.Width(s.Fill), s.LineHeight(1.35), s.Dynamic(func() s.Attr {
				spec := theme.Of(theme.Parse(r.theme.Get()))
				col := spec.Text
				if dir {
					col = spec.Muted
				}
				if outline && selected() {
					return s.Of(s.TextColor(spec.Text), s.FontWeight(s.Bold))
				}
				return s.TextColor(col)
			}))
		})
}

func (r *Reader) documentPane() {
	if r.editPane() {
		return
	}
	sv := ui.ScrollView().
		Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0), s.Dynamic(func() s.Attr {
			return s.Background(theme.Of(theme.Parse(r.theme.Get())).Page)
		})).
		Scrollbars(false).
		TrackScroll(r.scroll).
		Focusable().
		AutoFocus(ui.FocusOptions{PreventScroll: true}).
		ContextMenu(func(m *ui.Menu) { m.EditItems(); m.Separator(); r.fillDocMenu(m, r.docSelection()) })
	r.docView = sv
	c, size := ui.Current(), sv.Size()
	sv.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Dynamic(func() s.Attr {
			pad := documentPad()
			return s.Padding(pad, pad, 96, pad)
		})).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr {
				pane := r.paneWidth(size.Get().Width)
				if pane <= 0 {
					return s.Of()
				}
				_ = r.theme.Get()
				_, width, _ := r.pageColumn(c, pane, r.zoomSeen(), r.wideWanted())
				return s.MaxWidth(width)
			})).Children(func() {
				ui.Show(func() bool { return r.path.Get() == "" && r.source.Get() == "" }, func() {
					_ = r.recent.Get()
					r.md = nil
					r.welcomePane()
				})
				ui.Show(func() bool { return r.path.Get() != "" || r.source.Get() != "" }, func() {
					ui.Dynamic(func() {
						_ = r.theme.Get()
						_ = r.zoom.Get()
						_ = r.line.Get()
						_ = r.gen.Get()
						_ = r.linkRev()
						_ = r.appearanceTick()
						r.headBox = map[int]ui.Element{}
						lineChanged := r.opts != nil && r.opts.Theme != nil && r.opts.Theme.LineHeight != r.line.Peek()
						if lineChanged || r.findGen != r.gen.Peek() {
							r.findGen = r.gen.Peek()
							r.found = r.newHighlight()
							r.foundRev.Update(func(n int) int { return n + 1 })
						}
						r.opts = r.makeOptions()
						r.md = mdview.View(r.source, r.opts)
						r.md.HighlightText(r.found)
						r.outlineRev.Update(func(n int) int { return n + 1 })
					})
				})
				ui.Effect(func() {
					_ = r.gen.Get()
					_ = r.source.Get()
					_ = r.path.Get()
					_ = r.outlineRev.Get()
					if r.emptyWelcome() {
						return
					}
					r.syncOutline()
				})
				ui.Effect(func() {
					_ = r.scroll.Y()
					r.trackSection()
					r.navLayout()
				})
				// A place carried over from the other view waits for the
				// headings to be laid out, not for the reader to scroll.
				ui.Effect(func() {
					if size.Get().Width > 0 && r.spots.pending != nil {
						r.navLayout()
					}
				})
				ui.Watch(r.query.Get, func(string, string) {
					r.match.Set(0)
				})
				ui.Effect(func() {
					_ = r.gen.Get()
					_ = r.source.Get()
					if r.anchor.Peek() == "" {
						return
					}
					ui.Current().After(50*time.Millisecond, func() { r.anchor.Set("") })
				})
			})
		})
	})
}

func (r *Reader) trackSection() {
	heads := r.heads.Peek()
	if len(heads) == 0 {
		return
	}
	cur := heads[0].Anchor
	limit := float32(96)
	if r.viewAtEnd() {
		limit = 1e5
	}
	for _, h := range heads {
		if at, ok := r.headTop(h); ok && at <= limit {
			cur = h.Anchor
		}
	}
	if r.section.Peek() != cur {
		r.section.Set(cur)
	}
}

func (r *Reader) statusBar() {
	ui.Row().Style(s.Padding(4, 12), s.Gap(10), s.Align(s.Center), s.Background(s.Palette.Surface), s.NoShrink(true), s.MinHeight(26)).Children(func() {
		ui.Text(func() string { return r.errText.Get() }).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(theme.SizeCaption), s.Grow(1), s.LineHeight(1.35))
	})
}

func (r *Reader) showMath(tex string, size float32) {
	r.showMathWith(tex, size, r.spec())
}

func (r *Reader) showMathWith(tex string, size float32, spec theme.Spec) {
	f := r.math.Render(tex, size, mathtex.Display, spec.Text)
	if f.Err != "" || f.Box == nil {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4), s.Padding(8), s.Background(spec.CodeBg), s.Radius(10), s.BorderWidth(1), s.BorderColor(spec.CodeBorder)).Children(func() {
			ui.Text(tex).Style(s.Font(spec.CodeFont), s.FontSize(size*0.9), s.FontFeatures("liga=0,calt=0"))
			ui.Text(f.Err).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(theme.SizeCaption))
		})
		return
	}
	ascent, descent := f.LayoutAscent(), f.LayoutDescent()
	h := ascent + descent
	if h < size {
		h = size
	}
	w, _ := f.LayoutWidth()
	col := ui.Column().Style(s.Width(s.Fill), s.Align(s.Center))
	avail := col.Size()
	col.Children(func() {
		ui.Dynamic(func() {
			got := f
			drawSize := size
			if aw := avail.Get().Width; aw > 0 && w+8 > aw {
				drawSize = size * aw / (w + 8)
				got = r.math.Render(tex, drawSize, mathtex.Display, spec.Text)
			}
			a, d := got.LayoutAscent(), got.LayoutDescent()
			hh := a + d
			if hh < drawSize {
				hh = drawSize
			}
			ww, xo := got.LayoutWidth()
			ui.Box().
				Style(s.Width(ww+8), s.Height(hh+12), s.Overflow(s.Visible)).
				Draw(func(p *ui.Painter, box ui.Rect) {
					mathtex.Paint(p, got.Box, box.X+4+xo, box.Y+6+a, spec.Text)
				}).
				Label(tex)
		})
	})
}

func (r *Reader) inlineMath(tex string, size float32) (mdview.InlineObject, bool) {
	return r.inlineMathWith(tex, size, theme.Of(theme.Parse(r.theme.Peek())))
}

func (r *Reader) inlineMathWith(tex string, size float32, spec theme.Spec) (mdview.InlineObject, bool) {
	size = mathtex.InlineSize(tex, size)
	f := r.math.Render(tex, size, mathtex.Inline, spec.Text)
	if f.Err != "" || f.Box == nil {
		return mdview.InlineObject{}, false
	}
	width, xoff := f.LayoutWidth()
	ascent, descent := f.LayoutAscent(), f.LayoutDescent()
	return mdview.InlineObject{
		Width:  width,
		Height: ascent,
		Depth:  descent,
		Draw: func(p *ui.Painter, box ui.Rect) {
			mathtex.Paint(p, f.Box, box.X+xoff, box.Y+ascent, spec.Text)
		},
	}, true
}

func (r *Reader) showDiagram(src string) {
	r.showDiagramWith(src, r.spec(), r.zoom.Peek())
}

func (r *Reader) showDiagramWith(src string, spec theme.Spec, zoom float32) {
	if zoom <= 0 {
		zoom = 1
	}
	col := ui.Column().Style(s.Width(s.Fill), s.Align(s.Center))
	r.armDiagramTap(col, src)
	size := col.Size()
	col.Children(func() {
		ui.Dynamic(func() {
			avail := size.Get().Width
			if avail <= 0 {
				avail = r.viewW.Peek() - 96
			}
			if avail <= 0 {
				avail = 800
			}
			avail = float32(int(avail/8) * 8)
			if avail < 8 {
				avail = 8
			}
			got := r.diagram.Render(src, string(spec.Name), spec.Diagram, float64(avail), float64(spec.FontSize*zoom))
			if got.Err != "" || got.Parsed == nil {
				ui.Column().Style(s.Gap(4), s.Padding(8), s.Background(spec.CodeBg), s.Radius(10)).Children(func() {
					ui.Text(src).Style(s.Font(spec.CodeFont), s.FontSize(theme.SizeUI), s.FontFeatures("liga=0,calt=0"))
					msg := got.Err
					if msg == "" {
						msg = "图表无法渲染"
					}
					ui.Text(msg).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(theme.SizeCaption))
				})
				return
			}
			props := peleui.DiagramProps{LayoutWidth: float64(avail), Label: "图表"}
			if got.Drawing != nil {
				props.Drawing = got.Drawing
				w := float32(got.Width)
				h := float32(got.Height)
				if w > avail && w > 0 {
					h = h * avail / w
					w = avail
				}
				props.Width = w
				props.Height = h
			}
			peletheme.ScopedFunc(func() *token.Theme { return spec.Diagram }, func() {
				peleui.Diagram(got.Parsed, props)
			})
		})
	})
}

func hoverMotion() s.Attr {
	return ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 150 * time.Millisecond}})
}

func panelMotion() s.Attr {
	return ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 220 * time.Millisecond}})
}
