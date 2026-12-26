---
title: ソリューション
---

## 自分自身を確認してください

::: answer chk:sysf-rules
1. $\mathrm{id} = \Lambda X.\lambda x{:}X.x$ は、var によるタイプ $\forall X.X \to X$、${\to}\mathrm{I}$ および ${\forall}\mathrm{I}$ を持ちます。次に、${\forall}\mathrm{E}$ と $B = \forall X.X \to X$ を組み合わせると $\vdash \mathrm{id}\,[\forall X.X \to X] : (\forall X.X \to X) \to \forall X.X \to X$ が得られ、${\to}\mathrm{E}$ と $\mathrm{id}$ の 2 番目のコピーを組み合わせると、タイプ $\forall X.X \to X$ が得られます。 `sysf -check` は、$\mathrm{id}$ をリーフとして持つ同じツリーを印刷します。
2. $\forall W.X \to W \to Y$: バインドされた $Y$ の名前が変更されるため、置換された $Y$ はキャプチャされません。
3. $\beta\forall$ ステップで $(\lambda x{:}A.x)\,N$ に進み、次に $\beta$ ステップで $N$ に進みます。消去は $(\lambda x.x)\,|N|$、再び $(\lambda x.x)\,|N|$、および $|N|$ です。
:::

::: answer chk:sysf-encodings
1. $\mathrm{and} = \lambda a{:}\mathrm{Bool}.\lambda b{:}\mathrm{Bool}.a\,[\mathrm{Bool}]\,b\,\mathrm{false}$。
2. $\lambda x$ がないため、$\Lambda X.\lambda f.\lambda x.f^n x$ という形式はありません。 $[A]$、$f$、$a$ に適用すると、$\overline{1}$ と同様に、$f\,a$ になります。そのη展開は $\overline{1}$ です。
3. $\mathrm{cons}\,[A]\,a\,(\mathrm{cons}\,[A]\,b\,(\mathrm{nil}\,[A]))$。追加は $\Lambda X.\lambda c{:}A \to X \to X.\lambda n{:}X.c\,a\,(c\,b\,n)$、つまり $[a, b]$ の通常形式です。 `sysf -norm` は、$a = \overline{1}$、$b = \overline{2}$ の $26$ ステップでそれを見つけます。
:::

::: answer chk:sysf-logic
1. $\lambda p{:}A \wedge B.\Lambda X.\lambda k{:}B \to A \to X.p\,[X]\,(\lambda a{:}A.\lambda b{:}B.k\,b\,a)$。
2. $\Lambda X.\lambda k{:}(\forall Y.Y \to X).k\,[\forall Z.Z \to Z]\,\mathrm{id}$、$B = \forall Z.Z \to Z$ および $M = \mathrm{id}$ を含む @prop:sysf-connectives のパート 4 による。この式は、ある命題が成り立つことを示しており、$\forall Z.Z \to Z$ は成り立つ命題です。
3. そうでなければ、ルールは行き過ぎであることがわかります。 $A = Y$、$C = Y$、および $N = y$ を使用すると、オープン仮定なしで $\exists Y.Y$ の閉じた証明が $Y$ の証明に変わり、${\forall}\mathrm{I}$ は $\bot$ の閉じた証明を与えます。つまり、$P\,[Y]$ はバインド変数の名前変更後、$\forall Y'.Y' \to Y$ 型の引数を期待しますが、$\Lambda Y.\lambda y{:}Y.y$ にはこの型がありません。
:::

::: answer chk:sysf-parametricity
1. すべてのクローズドタイプ $B$、$C$、すべての $R : B \leftrightarrow C$、およびすべての $(b, c), (b', c') \in R$: $(f\,[B]\,b\,b', g\,[C]\,c\,c') \in R$。
2. $u =_\beta b$ と $u =_\beta u'$ の場合、$=_\beta$ は同等であるため、$u' =_\beta b$ になります。 $v$ にも同じことが当てはまります。
3. 両側は $\mathrm{nil}\,[C]$ と β に等しく、空のリストのマップは空です。この命題は、この $r$ についてはそれ以上何も語っていません。
:::

## ソリューション

::: solution exr:sysf-derive
$\mathrm{id}\,[\mathrm{Bool}]\,\mathrm{true}$ の場合: $\vdash \mathrm{id} : \forall X.X \to X$ からの ${\forall}\mathrm{E}$ による前提条件 $\vdash \mathrm{id}\,[\mathrm{Bool}] : \mathrm{Bool} \to \mathrm{Bool}$ を持つ ${\to}\mathrm{E}$、および変数 $x : X, y : X \vdash x : X$ 上の 2 つの ${\to}\mathrm{I}$ を介した ${\forall}\mathrm{I}$ による $\vdash \mathrm{true} : \mathrm{Bool}$。 $\mathrm{comp}$ の場合: $g : Y \to Z, f : X \to Y, x : X$ のコンテキストでは、${\to}\mathrm{E}$ は $f\,x : Y$ を与え、次に $g\,(f\,x) : Z$ を与えます。 3 つの ${\to}\mathrm{I}$ は空のコンテキストで $(Y \to Z) \to (X \to Y) \to X \to Z$ を与え、コンテキストが空であるため副条件が成立する 3 つの ${\forall}\mathrm{I}$ は型を与えます。 `sysf -check` は、$\mathrm{id}$ と $\mathrm{true}$ をデフォルトの葉として出力します。
:::

::: solution exr:sysf-typable
1. $\forall X.X \to (X \to X) \to X$。
2. ${\to}\mathrm{E}$ で失敗します。$x$ のタイプは $\forall X.X \to X$ ですが、これは矢印ではありません。 $x\,[\forall X.X \to X]\,x$ のように、この用語にはインスタンスが必要です。
3. ${\forall}\mathrm{E}$ で失敗します。$x$ のタイプは $X$ ですが、これはタイプ $\forall X.A$ ではありません。
:::

::: solution exr:sysf-bool-ops
$\mathrm{or} = \lambda a{:}\mathrm{Bool}.\lambda b{:}\mathrm{Bool}.a\,[\mathrm{Bool}]\,\mathrm{true}\,b$。通常の順序では、$\mathrm{or}\,\mathrm{false}\,\mathrm{true}$ は $\mathrm{false}\,[\mathrm{Bool}]\,\mathrm{true}\,\mathrm{true}$ まで 2 つの $\beta$ ステップ、$(\lambda x{:}\mathrm{Bool}.\lambda y{:}\mathrm{Bool}.y)\,\mathrm{true}\,\mathrm{true}$ まで $\beta\forall$ ステップ、および $\mathrm{true}$ まで 2 つの $\beta$ ステップを実行します: $4$ $\beta$ ステップおよび $1$ $\beta\forall$ ステップ`sysf -norm`が印刷されます。
:::

::: solution exr:sysf-exp
1. $\mathrm{exp}_1$、$n\,[\mathrm{Nat}] : (\mathrm{Nat} \to \mathrm{Nat}) \to \mathrm{Nat} \to \mathrm{Nat}$、$\mathrm{mul}\,m : \mathrm{Nat} \to \mathrm{Nat}$。 $\mathrm{exp}_2$、$m\,[X] : (X \to X) \to X \to X$、つまり $(X \to X) \to (X \to X)$ では、$n\,[X \to X]\,(m\,[X]) : (X \to X) \to X \to X$、${\forall}\mathrm{I}$ は $\mathrm{Nat}$ になります。 @prop:sysf-numerals、$\mathrm{exp}_1\,\overline{m}\,\overline{n} \twoheadrightarrow_\beta (\mathrm{mul}\,\overline{m})^n\,\overline{1} \twoheadrightarrow_\beta \overline{m^n}$ による。 $\mathrm{exp}_2$、$\overline{m}\,[X]\,f \twoheadrightarrow_\beta \lambda x{:}X.f^m x$、$\overline{m}\,[X]\,(\lambda x{:}X.f^j x) \twoheadrightarrow_\beta \lambda x{:}X.f^{jm} x$用。したがって、$n \ge 1$ の帰納法により、$\overline{m}\,[X]$ を $f$ に $n$ 倍に適用すると、$\lambda x{:}X.f^{m^n} x$ と $\mathrm{exp}_2\,\overline{m}\,\overline{n} \twoheadrightarrow_\beta \overline{m^n}$ が得られます。 $n = 0$ の場合、$0$ 倍の適用により $f$ が得られるため、@prop:sysf-booleans の特別正規項である $\mathrm{exp}_2\,\overline{m}\,\overline{0} \twoheadrightarrow_\beta \Lambda X.\lambda f{:}X \to X.f$ が得られます。 $\overline{1}$ 以外の正規形なので、@thm:sysf-church-rosser では $\overline{1}$ とβ等価ではありませんが、$\overline{1}$ はその η 展開です。
2. $\overline{2}$、$\overline{3}$: $\mathrm{exp}_1$ は $206$ ステップ ($160$ $\beta$、$46$ $\beta\forall$) を実行し、$\mathrm{exp}_2$ は $24$ ($16$ $\beta$、$8$ $\beta\forall$) を実行します。 1 つ目は、加算を繰り返すことで各べき乗を数値として構築します。 2 番目は反復子を構成し、数値 $\overline{8}$ は正規形式でのみ表示されます。
3. どちらも、1 つの $N_A$ ですべてに対応します。 $\lambda m.\lambda n.n\,(\mathrm{mul}\,m)\,\overline{1}$の消去には$n : N_{N_A}$が必要で、$\mathrm{exp}_2$の消去$\lambda m.\lambda n.n\,m$には$m : N_A$と$n : N_{A \to A}$が必要です。システム F では、両方のタイプで 1 つの数字が使用されます。
:::

::: solution exr:sysf-sum-swap
$\mathrm{swap} = \Lambda A.\Lambda B.\lambda s{:}A + B.s\,[B + A]\,(\mathrm{inr}\,[B]\,[A])\,(\mathrm{inl}\,[B]\,[A])$;最初の関数の型は $A \to B + A$ で、2 番目の関数の型は $B \to B + A$ です。続いて$\mathrm{swap}\,[A]\,[B]\,(\mathrm{inl}\,[A]\,[B]\,a) \twoheadrightarrow_\beta \mathrm{inl}\,[A]\,[B]\,a\,[B + A]\,(\mathrm{inr}\,[B]\,[A])\,(\mathrm{inl}\,[B]\,[A]) \twoheadrightarrow_\beta \mathrm{inr}\,[B]\,[A]\,a$。 $\overline{2}$ の場合、`sysf -norm` は $12$ ステップ ($5$ $\beta$、$7$ $\beta\forall$) を経て、$\mathrm{inr}\,[\mathrm{Bool}]\,[\mathrm{Nat}]\,\overline{2}$ の標準形式になります。
:::

::: solution exr:sysf-two-points
$R$ は変換中、$(\mathrm{true}, b) \in R$ は $\mathrm{true}\,[B]\,b\,c =_\beta b$ 以降、$(\mathrm{false}, c) \in R$ は閉じられています。 @thm:sysf-abstraction、$(M, M) \in [\![\forall X.X \to X \to X]\!]$ による。第3項に$\mathrm{Bool}$、$B$、$R$があり、第2項が2回あると$(M\,[\mathrm{Bool}]\,\mathrm{true}\,\mathrm{false}, M\,[B]\,b\,c) \in R$となり、これが主張となります。
:::

::: solution exr:sysf-exists
1. タイプ $A[Y := \mathrm{Bool}]$ の $A = Y \times (Y \to \mathrm{Bool})$、$B = \mathrm{Bool}$、および $M = \mathrm{pair}\,[\mathrm{Bool}]\,[\mathrm{Bool} \to \mathrm{Bool}]\,\mathrm{true}\,\mathrm{not}$ を考えてみましょう。
2. $\mathrm{run} = \lambda p{:}T.p\,[\mathrm{Bool}]\,(\Lambda Y.\lambda q{:}Y \times (Y \to \mathrm{Bool}).\mathrm{snd}\,[Y]\,[Y \to \mathrm{Bool}]\,q\,(\mathrm{fst}\,[Y]\,[Y \to \mathrm{Bool}]\,q))$、$C = \mathrm{Bool}$による消去。 `sysf -norm` は、$\mathrm{not}\,\mathrm{true}$ の値である $\mathrm{false}$ まで $31$ ステップ ($18$ $\beta$、$13$ $\beta\forall$) を実行します。
3. 状態のタイプは $Y$ です。それを返すには除去に $C = Y$ が必要で、サイド条件により $C$ の $Y$ が禁止されます。プログラムはメソッドを通じてのみ状態を使用できます。これは、タイプ $\exists Y.A$ がデータのタイプを隠す方法です。
:::

::: solution exr:sysf-lean-connectives
```lean
def ImpOr (A B : Prop) : Prop := ∀ C : Prop, (A → C) → (B → C) → C
def ImpEx {α : Type} (P : α → Prop) : Prop := ∀ C : Prop, (∀ a, P a → C) → C

theorem impOr_iff (A B : Prop) : ImpOr A B ↔ A ∨ B :=
  Iff.intro (fun h => h (A ∨ B) Or.inl Or.inr) (fun h _ f g => h.elim f g)

theorem impEx_iff {α : Type} (P : α → Prop) : ImpEx P ↔ ∃ a, P a :=
  Iff.intro (fun h => h (∃ a, P a) (fun a p => ⟨a, p⟩)) (fun ⟨a, p⟩ _ k => k a p)

#print axioms impOr_iff  -- does not depend on any axioms
#print axioms impEx_iff  -- does not depend on any axioms
```
:::

::: solution exr:sysf-erasure
1. $M$ の誘導により;消去すると型が削除され、型の置換では型のみが変更されます。
2. ルートでは、パート 1 による $|(\lambda x{:}A.M)\,N| = (\lambda x.|M|)\,|N| \to_\beta |M|[x := |N|] = |M[x := N]|$、および $|(\Lambda X.M)\,[B]| = |M| = |M[X := B]|$。項内のステップは、消去と同じ場所にステップを与えるか、$\beta\forall$ ステップの場合はステップを与えません。
3. $M[X := B]$ はタイプのみを変更するため、$\beta\forall$ ステップは 1 つの $\Lambda$ を削除し、何も追加しません。したがって、期中の $\Lambda$ の数は減少します。
4. パート 3 では、$M$ の無限削減は無限に多くの $\beta$ ステップを持ち、パート 2 ではその消去は $|M|$ の無限削減になります。
:::

::: solution exr:sysf-numeral-free
$\rho X = R$ とすると、$(u, v)$ と $h\,u =_\beta v$ のペアの関係になります。次に、$(k, k') \in [\![X \to X]\!]\rho$: $h\,u =_\beta v$ の場合は、$h\,(k\,u) =_\beta k'\,(h\,u) =_\beta k'\,v$。 $(b, h\,b) \in R$も。 @thm:sysf-abstraction および第 3 条および第 2 条による、$(M\,[B]\,k\,b, M\,[C]\,k'\,(h\,b)) \in R$ の請求。 $\overline{n}$ の場合は、$h\,(k^n b) =_\beta k'^n (h\,b)$ となります。 $\Lambda X.\lambda f{:}X \to X.f$の場合は$h\,(k\,b) =_\beta k'\,(h\,b)$、ケースは$n = 1$となります。
:::

::: solution exr:sysf-identity-extension
$b' = b\,[\mathrm{Bool}]\,\mathrm{true}\,\mathrm{false}$ とし、$B$、$C$、$R$、$(u, u'), (v, v') \in R$ を与えます。 $(b\,[B]\,u\,v, b'\,[C]\,u'\,v') \in R$が必要です。リレーション $R''$ は変換中閉じられています。 $\mathrm{true}\,[C]\,u'\,v' =_\beta u'$から$(u, \mathrm{true}) \in R''$、そして同様に$(v, \mathrm{false}) \in R''$。 @thm:sysf-abstraction、$(b, b) \in [\![\mathrm{Bool}]\!]$ なので、$B$、$\mathrm{Bool}$、$R''$ を含む条項 3 は $(b\,[B]\,u\,v, b') \in R''$、つまり $(b\,[B]\,u\,v, b'\,[C]\,u'\,v') \in R$ になります。
:::

::: solution exr:sysf-filter
定理: $\mathrm{map}\,[B]\,[C]\,f\,(s\,[B]\,(\lambda u{:}B.p\,(f\,u))\,l) =_\beta s\,[C]\,p\,l'\,[\mathrm{List}\,C]\,(\mathrm{cons}\,[C])\,(\mathrm{nil}\,[C])$。 @prop:sysf-mapの証明と同様に、$\rho X = R$を$f$のグラフとする。 @thm:sysf-abstraction、$\mathrm{Bool}$ 型の各閉 $t$ の $(t, t) \in [\![\mathrm{Bool}]\!]$ により、@lem:sysf-relation のパート 1 により、$\mathrm{Bool}$ のβ等閉項のすべてのペアは $[\![\mathrm{Bool}]\!]$ になります。したがって、$(\lambda u{:}B.p\,(f\,u), p) \in [\![X \to \mathrm{Bool}]\!]\rho$: $f\,u =_\beta v$ の場合は、$p\,(f\,u) =_\beta p\,v$ となります。その証明から $(l, l') \in [\![\mathrm{List}\,X]\!]\rho$、$(s\,[B]\,(\lambda u.p\,(f\,u))\,l, s\,[C]\,p\,l') \in [\![\mathrm{List}\,X]\!]\rho$、そしてその証明の終わりが定理を与えます。フィルターの場合、$f$ をマップしてから $p$ を満たすエントリを保持することは、イメージが $p$ を満たすエントリを保持してから $f$ をマップするのと同じであると述べています。
:::

::: solution exr:sysf-wadler1989
$E : B \leftrightarrow B$ をβ等式、$G : B \leftrightarrow C$ を $f$ のグラフ、$\rho$ で $X$ を $E$ に、$Y$ を $G$ に送信します。 @thm:sysf-abstraction と第 3 項を 2 回実行すると、$(m\,[B]\,[B], m\,[B]\,[C]) \in [\![(X \to Y) \to \mathrm{List}\,X \to \mathrm{List}\,Y]\!]\rho$ になります。 $u =_\beta u'$ は $f\,((\lambda x.x)\,u) =_\beta f\,u'$ を与えるため、ペア $(\lambda x{:}B.x, f)$ は $[\![X \to Y]\!]\rho$ に含まれます。 $f$ のアイデンティティを使用した @prop:sysf-map の証明の最初のステップでは、$(l, l) \in [\![\mathrm{List}\,X]\!]\rho$ が得られます。したがって、$(m\,[B]\,[B]\,(\lambda x.x)\,l, m\,[B]\,[C]\,f\,l) \in [\![\mathrm{List}\,Y]\!]\rho$、そしてその証明の終わり、$c_1 = \lambda a.\lambda t.\mathrm{cons}\,[C]\,(f\,a)\,t$、$c_2 = \mathrm{cons}\,[C]$、および $\mathrm{nil}\,[C]$ により、方程式が得られます。
:::

::: solution exr:sysf-reynolds1984
1. $F(\mathrm{id})(\varphi) = \lambda q.\varphi(q) = \varphi$、および$F(g' \circ g)(\varphi) = \lambda q.\varphi(q \circ g' \circ g) = F(g')(F(g)(\varphi))$。
2. $(F(T), F(\mathrm{in}))$ は代数なので、$h \colon T \to F(T)$ と $h \circ \mathrm{in} = F(\mathrm{in}) \circ F(h)$ が存在します。次に、$\mathrm{id}_T$ と同様に、$\mathrm{in} \circ h$ は $(\mathrm{in} \circ h) \circ \mathrm{in} = \mathrm{in} \circ F(\mathrm{in} \circ h)$ を満たすので、一意性により $\mathrm{in} \circ h = \mathrm{id}_T$ になります。そして$h \circ \mathrm{in} = F(\mathrm{in} \circ h) = \mathrm{id}$。
3. $U = S \to D$ と $d_0 \ne d_1$ を $D$ にします。対角論によると、$U$ から $U \to D = F(S)$ への全射はありません。$e \colon U \to F(S)$ の場合、関数 $q \mapsto$ ($e(q)(q)$ 以外の要素) は $e$ の値ではありません。 $s$ から、$s$ および $d_0$ の $d_1$ である関数へのマップは、インジェクション $S \to U$ です。射出 $F(S) \to S$ は射出 $F(S) \to U$ を与え、$F(S)$ は空ではないので射出 $U \to F(S)$ を与えます。
4. パート 2 によって、初期代数は全単射 $\mathrm{in} \colon F(T) \to T$ を与えますが、$D$ には $\mathrm{true}$ と $\mathrm{false}$ という 2 つの要素があるため、パート 3 ではこれが禁止されています。
:::
