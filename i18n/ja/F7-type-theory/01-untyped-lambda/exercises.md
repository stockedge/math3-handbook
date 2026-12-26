---
title: 演習
---

::: exercise exr:ulc-free-variables {level=1}
各用語について、そのツリーを描画し、@fig:ulc-tree のように各バインドされた出現をその $\lambda$ に結合し、その自由変数とそのサイズを見つけます。終了した条件はどれですか?

1. $\lambda x.x y(\lambda y.y x)$
2. $(\lambda x.x x)(\lambda y.y z)x$
3. $x(\lambda x.\lambda y.x z)y$
4. $\lambda x.\lambda y.y(\lambda z.z x)$
:::

::: exercise exr:ulc-reduce-k {level=1}
$(\lambda x.\lambda y.x)a b$ と $(\lambda x.\lambda y.y)a b$ を一度に 1 β ステップずつ通常の形式に還元します。次に、$S K K a$ を通常の順序で、@sec:ulc-beta-eta と同様に $S$ と $K$ で還元し、項 $S K K$ がどの関数として動作するかを言います。
:::

::: exercise exr:ulc-indices {level=1}
1. $\lambda x.\lambda y.x(\lambda z.z y)$、$\lambda x.(\lambda y.y x)(\lambda z.x z)$、$Y = \lambda f.(\lambda x.f(x x))(\lambda x.f(x x))$ を de Bruijn インデックスに変換します。
2. $\lambda.\lambda.0\,(\lambda.2\,1\,0)$ と $(\lambda.0\,0)(\lambda.\lambda.1)$ を名前付きの用語に戻します。
:::

::: exercise exr:ulc-alpha {level=1}
最初に @def:ulc-alpha を使用して、次に @def:ulc-de-bruijn の変換を使用して、どのペアが α に相当するかを決定します。

1. $\lambda x.\lambda y.x y(\lambda z.z)$ および $\lambda y.\lambda x.y x(\lambda x.x)$
2. $\lambda x.\lambda y.x y z$ および $\lambda z.\lambda y.z y x$
3. $\lambda x.x(\lambda x.x)$ および $\lambda y.y(\lambda x.y)$
4. $\lambda x.\lambda x.x$ および $\lambda y.\lambda x.x$
:::

::: exercise exr:ulc-rename {level=2}
@def:ulc-substitution を使用して各置換を計算し、各 $\lambda$ に適用される句に名前を付けます。

1. $(\lambda y.x y)[x := y z]$
2. $(\lambda x.\lambda y.x y z)[z := x y]$
3. $(\lambda y.y(\lambda x.x y))[x := y]$
:::

::: exercise exr:ulc-develop {level=2}
1. すべての用語 $M$ について $M \Rightarrow M^*$ であることを証明します。
2. $M = \Omega$、$M = (\lambda x.(\lambda y.y x)z)w$、および $M = (\lambda x.x x x)(\lambda x.x x x)$ の $M^*$ を計算します。
3. $M = (\lambda x.x x)(\lambda y.(\lambda z.z)y)$ にしましょう。 $M^*$ が正規形ではなく、$M^{**}$ が $M$ の正規形であることを示します。
:::

::: exercise exr:ulc-weak-not-strong {level=2}
1. 弱く正規化しているが強く正規化していない閉じた項を与えてください。
2. 強く正規化する項のすべての部分項が強く正規化していることを証明します。
3. パート 2 は正規化が弱い項では失敗することを示します。
4. $M N$ が弱く正規化されないように、強い正規化項 $M$ と $N$ を与えます。
:::

::: exercise exr:ulc-eta {level=2}
@prop:ulc-eta-confluent の最初の主張を証明します。$M \to_\eta N_1$ と $M \to_\eta N_2$ の場合は $N_1 = N_2$、または $N_1 \to_\eta P$ と $N_2 \to_\eta P$ を伴う $P$ が存在します。まず、η ステップが自由変数のセットを変更しないことを示します。
:::

::: exercise exr:ulc-substitution-lemma-fails {level=2}
条件 $x \notin \operatorname{FV}(L)$ がなければ @thm:ulc-substitution-lemma が false であることを例で示し、その条件を使用する証明の場合を見つけます。
:::

::: exercise exr:ulc-twenty {level=2 compute=true}
@sec:ulc-strategies のテーブルの行 5、13、および 19 を通常の順序および適用順序で手動で削減し、テーブル内のステップ数を確認します。次に、通常の順序のトレースを出力するパッケージのコマンド `ulc` と、適用順序のトレースをフラグ `-a` で出力して、削減を確認します。
:::

::: exercise exr:ulc-lean-shift {level=2 lean=true}
Lean では、インデックス付きで名前付き変数のない項を、コンストラクター `var`、`lam`、`app` を使用した帰納型 `Tm` として定義し、@def:ulc-shift のシフト $\mathrm{shift}^1_c$ を関数 `Tm.shift (c : Nat) : Tm → Tm` として定義します。 `rfl` で $M = 0\,(\lambda.0\,1)$ を確認してください。次に、項のサイズを定義し、シフトによって項のサイズが変化しないことを証明します。
:::

::: lean exr:ulc-lean-shift
:::

::: exercise exr:ulc-substitution-alpha {level=3}
@thm:ulc-substitution-lemma の証明の冒頭の 2 つの事実を証明します。

1. $x \notin \operatorname{FV}(M)$ の場合は、ツリーとして $M[x := N] = M$ になります。
2. $M =_\alpha M'$の場合は$M[x := N] =_\alpha M'[x := N]$。

$x \in \operatorname{FV}(M)$のときは$\operatorname{FV}(M[x := N]) = (\operatorname{FV}(M) \setminus \{ x \}) \cup \operatorname{FV}(N)$であることも証明してください。
:::

::: exercise exr:ulc-de-bruijn-proof {level=3}
@thm:ulc-de-bruijn のパート 2 を証明します。 $x$ および $N$ の自由変数とは異なる $M$ のバインド変数を選択します。次に、$M$ の帰納法により、長さ $k$: $\ulcorner M[x := N] \urcorner_\Gamma = \ulcorner M \urcorner_{x, \Gamma}[k := \ulcorner N \urcorner]$ の、$M$ の束縛変数の名前のすべてのリスト $\Gamma$ に対するステートメントを証明します。
:::

::: exercise exr:ulc-triangle-proof {level=3}
@lem:ulc-parallel のパート 3 を証明します: $M \Rightarrow M'$ と $N \Rightarrow N'$ の場合、$M[x := N] \Rightarrow M'[x := N']$。最初に、$M \Rightarrow M'$ が $\operatorname{FV}(M') \subseteq \operatorname{FV}(M)$ を暗黙的に示すことを示します。
:::

::: exercise exr:ulc-church-rosser-proof {level=3}
$M$ と $N$ が共通のリダクトを持つ場合は、$M \downarrow N$ と書き込みます。 $\downarrow$ が同値関係であり、その中に $\to_\beta$ が含まれることを証明します。 @prop:ulc-unique-normal-form のパート 1 を終了します。次に、$M =_\beta N$ と $N$ が正規形であれば、$M \twoheadrightarrow_\beta N$ であることを証明します。
:::

::: exercise exr:ulc-nu {level=3}
1. 各ノードが有限の数の子を持ち、ルートからの無限のパスを持たないツリーは有限です。これを証明してください。
2. $M \in \mathrm{SN}$ ごとに $\nu(M)$ が存在し、$M \to_\beta N$ の場合は $\nu(M) > \nu(N)$ が存在すると結論付けます。
3. @fig:ulc-opening から $\nu((\lambda x.x x)((\lambda y.y)z)) = 3$ を表示します。
:::

::: exercise exr:ulc-church1941 {level=4 source=church1941}
λI 計算では、$\lambda x.M$ は $x \in \operatorname{FV}(M)$ の場合のみの項です。 1930 年代のチャーチの微積分にはこの制限があり、彼の本では完全な微積分 [@church1941] の隣に λI 微積分を扱っています。

1. $K$ が λI 項ではないこと、$I$ と $\Omega$ が λI 項であること、そして $(\lambda x.y)\,\Omega$ がλI 項ではないことを示します。
2. β ステップが λI 項を λI 項に変換し、自由変数のセットを変更しないことを示します。
3. λI 計算では、β ステップがステップを持つ部分項を決して削除しないことを示します。$(\lambda x.M) N$ が λI 項で、$N$ が無限リダクションを持つ場合、$M[x := N]$ も同様です。
4. @prop:ulc-omega のパート 2 の項と @sec:ulc-strategies の表の行 6 の項は、弱く正規化されていますが、強く正規化されていません。パート 3 では、λI 計算では許可されていない $\lambda$ がなぜそれぞれに必要なのかを説明します。
:::

::: exercise exr:ulc-takahashi {level=4 source=takahashi1995}
高橋氏の方法は他のルール体系にも適用できます。組み合わせロジックの項は、アプリケーションによって変数と 2 つの定数 $\mathsf{K}$ および $\mathsf{S}$ から構築され、項内の任意の場所にステップ $\mathsf{K} P Q \to P$ および $\mathsf{S} P Q R \to P R(Q R)$ が含まれます。これらの項の並列還元と完全展開を定義し、三角形の性質を証明し、ステップが合流すると結論付けます。
:::
