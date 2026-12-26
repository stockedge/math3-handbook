---
title: 演習
---

::: exercise exr:gchl-order-v3 {level=1}
$V_3 = L_3$ の 4 つの要素 $0, 1, \{1\}, 2$ を $<_{\mathbf{L}}$ で注文します。最初の 2 つは簡単です。 $\{1\}$ および $2$ の場合は、最初のコードが必要です。 @sec:absm-recursion のコーディングを使用します。$x_i \in x_j$ の場合は $(0, i, j)$、$x_i = x_j$ の場合は $(1, i, j)$、$(a, b, c) = ((a, b), c)$ を使用します。 $\#(1, 1, 0)$ と $\#(1, 1, 1)$ を計算し、より小さい番号を持つすべてのコードを調べます。
:::

::: exercise exr:gchl-contains-omega-one {level=1}
$\mathbf{V} = \mathbf{L}$ と仮定します。 $X \preccurlyeq L_{\omega_2}$ を $\omega_1 \subseteq X$ および $|X| = \aleph_1$ とします。 $X$の崩壊とは？ $\omega_1$ と $\omega_1$ のサブセット $A \in X$ では何をしますか? $X$ が推移的であることを示します。
:::

::: exercise exr:gchl-subsets-omega-one {level=1}
$\mathbf{L}$ には、$\omega_1$ の $\omega_2$ サブセットが正確に存在することを示します。 $\mathbf{L}$には$\omega_1$から$\omega_1$までの機能がいくつありますか?ここで、$\omega_1$ と $\omega_2$ は、$\mathbf{L}$ の意味を持ちます。
:::

::: exercise exr:gchl-konig {level=1}
$T$ を、有限の空ではないレベルを持つ高さ $\omega$ のツリーとする。 $T$ に cofinal 分岐があることを証明します。可算レベルを持つ高さ $\omega_1$ の木のどの時点で証明が失敗しますか?
:::

::: exercise exr:gchl-l-omega-one {level=2}
$\mathbf{V} = \mathbf{L}$ と仮定します。べき集合公理を除く ZFC のすべての公理が $L_{\omega_1}$ で真であり、そこでべき集合公理が偽であることを示します。 $L_{\omega_1}$ では「各セットは数えられる」は本当ですか?
:::

::: exercise exr:gchl-reals-order-type {level=2}
$\mathbf{V} = \mathbf{L}$ と仮定します。 $\mathcal{P}(\omega)$ 上の $<_{\mathbf{L}}$ の注文タイプが $\omega_1$ であることを示します。 $L_{\omega_1}$ および $\mathcal{P}(\omega_1)$ における $<_{\mathbf{L}}$ の注文タイプは何ですか?
:::

::: exercise exr:gchl-diamond-functions {level=2}
$\Diamond$ と仮定します。各関数 $f : \omega_1 \to \omega_1$ の集合 $\{\alpha : f \restriction \alpha = f_\alpha\}$ が定常であるような、$\alpha < \omega_1$ に対する関数 $f_\alpha : \alpha \to \alpha$ があることを示します。 $\omega_1 \times \omega_1$ から $\omega_1$ とそのクロージャ ポイントのクラブへの全単射を使用します。
:::

::: exercise exr:gchl-diamond-injection {level=2}
$(A_\alpha : \alpha < \omega_1)$ をダイヤモンド列とします。このシーケンスのみを使用する式を使用して、$\mathcal{P}(\omega)$ から $\omega_1$ への注入を定義します。次に、$x \subseteq \omega$ ごとに、$\alpha$ と $A_\alpha = x$ のセットが固定であることを示します。したがって、ダイアモンド列は $\aleph_1$ のペアごとに素な定常集合を与えます。
:::

::: exercise exr:gchl-suslin-is-aronszajn {level=2}
それぞれの Suslin ツリーが Aronszajn ツリーであることを証明します。次に、可算レベルを持つ高さ $\omega_1$ の木には、共終分岐がある場合にのみ、不可算のチェーンがあることを示します。
:::

::: exercise exr:gchl-dense-orders {level=2}
$K$ を、可算密なサブセットを持つ、端点のない空でない密な線形順序とします。

1. $K$ が可算である場合、$K$ は $\mathbb{Q}$ と同型であることを示します。
2. $K$ が完全であれば、$K$ は $\mathbb{R}$ と同型であることを示します。つまり、上限を持つ空でない各サブセットには最小上限があります。
3. この 2 つのどちらにも同型でない順序 $K$ の例を挙げてください。
:::

::: exercise exr:gchl-special {level=2}
$T$ を @thm:gchl-aronszajn の証明におけるアロンザイン ツリーとする。 $T$ が数え切れないほど多くのアンチチェーンの結合であることを示します。 $\sup s$という数字を見てください。
:::

::: exercise exr:gchl-union-antichains {level=2}
$T$ を、可算多くのアンチチェーンの結合である高さ $\omega_1$ のツリーとする。 $T$ には数えられない連鎖がなく、$T$ は Suslin ツリーではないことを示します。
:::

::: exercise exr:gchl-first-sixteen {level=2 compute=true}
短いリストを使用して最初の 16 セットを @alg:gchl-order の順序で計算し、最初の 8 セットについては手動で、すべてについてパッケージ `examples/F9/diamond` を使用します。次に、式 $x_1 \in x_0$ を候補リストの前に置きます。 $L_3$ ではどのセットが最初の新しいセットになり、$L_4$ ではどのセットになりますか?
:::

::: exercise exr:gchl-guesses-lean {level=2 lean=true}
Leanで証明する: $\aleph_1$ エントリを含むリストに自然数の各セットが含まれる場合、連続体の基数は $\aleph_1$ になります。これは @prop:gchl-diamond-ch の最後のステップです。各 `x : Set ℕ` が何らかの `A i` になるように、インデックス タイプ `I` と `#I = ℵ₁` および関数 `A : I → Set ℕ` を使用してそれを記述します。
:::

::: exercise exr:gchl-omega-one-inaccessible {level=3}
1 つの実際の $a$ に対して、$\omega_1$ が $\mathbf{L}[a]$ でアクセスできない基数ではないとします。 $\omega_1^{\mathbf{L}[b]} = \omega_1$ で本物の $b$ が存在することを証明します。まず、$\mathbf{L}[a]$ で GCH を使用して、$\omega_1$ が $\mathbf{L}[a]$ の基となる $\mu$ の $\mathbf{L}[a]$ の後継であることを示します。次に、$\omega$ から $\mu$ へ、そして $b$ へ関数をコーディングします。
:::

::: exercise exr:gchl-diamond-stationary {level=3}
$S \subseteq \omega_1$ を静止させます。原則 $\Diamond_S$ は、$\{\alpha \in S : A \cap \alpha = A_\alpha\}$ が各 $A \subseteq \omega_1$ に対して静止しているように、$\alpha \in S$ に対して $A_\alpha \subseteq \alpha$ が存在することを示しています。 $\mathbf{V} = \mathbf{L}$の下で$\Diamond_S$を証明します。 $X \cap \omega_1 \in S$ が必要なので、可算サブモデル $X$ が 1 つだけでは十分ではありません。
:::

::: exercise exr:gchl-rigid-suslin {level=3}
恒等性がその唯一の自己同型である場合、ツリーは *剛体* です。 @thm:gchl-suslin-tree の証明を変更し、$\Diamond$ から剛体 Suslin ツリーを構築します。シーケンスにアンチチェーンだけでなく機能も推測させます。限界ステップでは、推測は恒等ではない $T \restriction \alpha$ の自己同型 $f$ である可能性があります。次に、一部のブランチ $b$ がノードを取得し、そのイメージ $f[b]$ がノードを取得しないようにブランチを選択します。
:::

::: exercise exr:gchl-kurepa {level=4 source=jech2003}
*クレパ ツリー* は、可算レベルと少なくとも $\aleph_2$ の共最終分岐を持つ高さ $\omega_1$ のツリーです。 $\mathbf{V} = \mathbf{L}$ と仮定します。この演習は、クレパ ツリーが存在するというソロベイの定理を証明します。

1. $\alpha < \omega_1$ の場合、$f(\alpha)$ を $L_\gamma \preccurlyeq L_{\omega_1}$ を含む最小の $\gamma > \alpha$ とします。 $f(\alpha)$ が存在することを示します。
2. $\mathcal{F}$ を、各 $\alpha < \omega_1$ の $B \cap \alpha \in L_{f(\alpha)}$ を含むすべての $B \subseteq \omega_1$ のセットとする。 $T$ を、$(\alpha, B \cap \alpha)$ と $B \in \mathcal{F}$ および $\alpha < \omega_1$ のすべてのペアのセットとし、$\alpha \le \alpha'$ および $y = y' \cap \alpha$ の場合は $(\alpha, y) \le (\alpha', y')$ で順序付けします。 $T$ は可算レベルを持つ高さ $\omega_1$ の木であり、異なる $B \in \mathcal{F}$ は異なる cofinal 分岐を与えることを示します。
3. $|\mathcal{F}| \le \aleph_1$ だとします。 $(B_\xi : \xi < \omega_1)$ を、$<_{\mathbf{L}}$ の順序での $\mathcal{F}$ のすべての要素の最初のリストとする。このリストが各 $X \preccurlyeq L_{\omega_2}$ の要素であることを示します。
4. $X_0$ を $L_{\omega_2}$ の最小の基本サブモデルとし、$\alpha_\nu = X_\nu \cap \omega_1$ とします。 $X_{\nu + 1}$ を $X_\nu \cup \{\alpha_\nu\} \subseteq X_{\nu + 1}$ の最小の基本サブモデルとし、極限で和集合を取ります。 $B = \{\alpha_\nu : \nu < \omega_1, \ \alpha_\nu \notin B_\nu\}$にしましょう。 $B$ がリストにないことを示します。
5. $L_\beta$ を $X_\nu$ の崩壊とします。 $\beta < f(\alpha_\nu)$ を示します。$\alpha_\nu$ のサイズについて $L_\beta$ と $L_{f(\alpha_\nu)}$ が述べていることを比較します。次に、$B \cap \alpha_\nu \in L_{f(\alpha_\nu)}$ を表示します。
6. $B \in \mathcal{F}$ を示して証明を終了します。
:::

## それについて話してください

- *友人に説明してください。* 実数は $\omega_5$ を使用して定義できます。なぜまだ $\mathbf{L}$ の可算段階にあるのかを @fig:gchl-real で説明してください。 「初歩的」という言葉は使わないでください。
- $\mathbf{V} = \mathbf{L}$ という文は真ですか、偽ですか、それともどちらでもありませんか?何が理由として考慮されますか?
- *教えてください。* 2 人のクラスメートが、$n = 4$ を使用してセクション 3.9 の推測ゲームをプレイします。 1 人は 4 つの推測を書き、もう 1 人は漏れるセットを見つけます。次に、ゲームが $\omega$ の場所に進むと何が変わるか尋ねてください。
- プロジェクト: 分母が最大 6 の有理数の増加シーケンスのツリーの最初の 4 レベルを描画するプログラムを作成します。次のレベルのノードはどのように選択されるのでしょうか?
