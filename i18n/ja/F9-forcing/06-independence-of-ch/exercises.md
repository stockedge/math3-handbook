---
title: 演習
---

これらの演習では、$M$ は ZFC の可算推移モデルです。

::: exercise exr:cnch-chain {level=1}
集合 $\{1, 2\}, \{2, 3\}, \{3, 4\}, \{4, 5\}, \{5, 6\}, \{6, 7\}, \{7, 8\}$ の中から 3 つのメンバーを持つ Δ システムを見つけます。そのルートは空ではないでしょうか?このファミリーの Δ システムには何人のメンバーが含まれますか?
:::

::: exercise exr:cnch-countable-family {level=1}
1. ファミリ $\{0\}, \{0, 1\}, \{0, 1, 2\}, \dots$ には 3 つのメンバーを持つ Δ システムが含まれていないため、無限のΔシステムも含まれていないことを示します。
2. $n \in \omega$ と $(A_i)_{i \in I}$ を、最大で $n$ 要素を持つセットの無限族とします。 $(A_i)_{i \in J}$ がΔ系となるような無限の $J \subseteq I$ が存在することを示します。証明ではバインドされた $n$ がどこで使用されますか?
:::

::: exercise exr:cnch-collapse-antichain {level=1}
$\operatorname{Fn}(\omega, \omega_1)$ でサイズ $\aleph_1$ のアンチチェーンを検索します。次に、各条件がちょうど 2 つの要素を持つこのサイズの *最大* アンチチェーンを見つけます。サイズ $\aleph_2$ のアンチチェーンがないのはなぜですか?
:::

::: exercise exr:cnch-aleph-three {level=1}
GCH が $M$ で true であるものとし、$G$ が $M$ ではなく $\operatorname{Fn}(\omega_3^M \times \omega, 2)$ 上で汎用であるものとします。 $M[G]$の$2^{\aleph_0}$とは何ですか? $M[G]$ では、$M$ にはいくつのレアルがあり、いくつのレアルはありませんか?
:::

::: exercise exr:cnch-power-omega-one {level=2}
GCH が $M$ で true であるものとし、$G$ が $M$ ではなく $\operatorname{Fn}(\omega_2^M \times \omega, 2)$ 上で汎用であるものとします。 $M[G]$ で $2^{\aleph_1} = \aleph_2$ が true であることを示します。したがって、$\omega$ と $\omega_1$ には同じ数のサブセットがあります。 $M[G]$の$2^{\aleph_2}$とは何ですか?
:::

::: exercise exr:cnch-aleph-omega-rows {level=2}
$\kappa$ を $M$ の無限基数とし、$G$ を $M$ 上の $\operatorname{Fn}(\kappa \times \omega, 2)$ のジェネリックとします。それ以外の仮説はありません。

1. $M[G]$ の $2^{\aleph_0}$ が、$M$ が $\kappa^{\aleph_0}$ と呼ぶ基数であることを示します。
2. $M$ に $2^{\aleph_0} = \aleph_{\omega + 5}$ を置き、$\kappa = \omega_\omega^M$ にします。 $M[G]$の$2^{\aleph_0}$とは何ですか?
:::

::: exercise exr:cnch-perfect-set {level=2}
$c$ を $M$ に対するコーエン実数とする。ツリー $T \subseteq 2^{< \omega}$ は、空でなく、$T$ の各要素に $T$ の 2 つの互換性のない拡張機能がある場合、*完璧* です。 $M[c]$ には、各 $x \in [T]$ が $M$ 上のコーエン実数となるような完全なツリー $T$ が含まれていることを示します。
:::

::: exercise exr:cnch-null-sets {level=2}
$c$ を $M$ に対するコーエン実数とする。

1. $M$ のコードを使用して、$c$ がメジャー ゼロの閉集合にないことを示します。$T \in M$ がツリーで、$[T]$ にメジャー ゼロがある場合は、$c \notin [T]$ になります。
2. $M$ にコードを持つ $c \in H$ を持つ小節 0 のセット $H$ を検索します。コードは、有限ワード $s$ のシーケンスの $M$ のシーケンスです。 $N_s$ カバー $H$ をどちらに設定するかを示します。
:::

::: exercise exr:cnch-ch-stays {level=2}
$c$ を $M$ に対するコーエン実数とする。 $2^{\aleph_0}$ が $M$ と $M[c]$ で同じ基数であることを示します。したがって、CH が $M$ で true であれば、$M[c]$ でも true になります。この場合、$M[c]$ には、$M$ のすべての実数を含む、サイズ $2^{\aleph_0}$ およびメジャー 0 の実数のセットがあることを示します。
:::

::: exercise exr:cnch-stationary {level=2}
$\mathbb{P}$ に $M$ の ccc を持たせ、$G$ を $M$ ではなく $\mathbb{P}$ 上で汎用的にします。

1. $C \in M[G]$ を $\omega_1$ のクラブとします。 $D \subseteq C$ を持つ $\omega_1$ にクラブ $D \in M$ があることを示します。
2. $S \in M$ を $M$ 内の $\omega_1$ の定常サブセットとする。 $S$ が $M[G]$ で静止していることを示します。
:::

::: exercise exr:cnch-diamond {level=2}
$\mathbb{P} = \operatorname{Fn}(\omega_1, 2, \omega_1)^M$ とし、$G$ を $M$ ではなく $\mathbb{P}$ で汎用とし、$g = \bigcup G$ とします。 $\alpha < \omega_1$の場合は$A_\alpha = \{\xi < \alpha : g(\alpha + \xi) = 1\}$とします。 $(A_\alpha : \alpha < \omega_1)$ が $M[G]$ のダイヤモンド列であることを示します。したがって、$\Diamond$ は $M[G]$ に当てはまり、@thm:gchl-suslin-tree までに $M[G]$ に Suslin ツリーが存在します。
:::

::: exercise exr:cnch-no-list {level=2}
$N$ と $A = \{a_n : n \in \omega\}$ を @sec:cnch-symmetric と同様にします。

1. @ex:cnch-list-name の名前 $\dot{\ell}$ がサポートされていないことを直接示します。これでは、リスト $n \mapsto a_n$ が $N$ にないことがまだ証明されていないのはなぜですか?
2. $A \in N$ と、$N$ の各関数 $f: \omega \to A$ が有限の範囲を持つことを示します。
3. $N$ において、集合 $A$ が有限集合のシーケンス $(F_n)_{n \in \omega}$ の和集合ではないことを示します。
:::

::: exercise exr:cnch-continuity {level=3}
$N$ には、次の 2 つのプロパティを持つ点 $b \in \mathbb{R}$ と関数 $f: \mathbb{R} \to \mathbb{R}$ があることを示します: $x_n \to b$ の各シーケンスの $f(x_n) \to f(b)$、および $f$ は $b$ で連続していません。これが不可能であるという通常の証明は、選択をどこに使用するのでしょうか?
:::

::: exercise exr:cnch-one-real {level=3}
$\kappa$ を $M$ の無限基数とし、$G$ を $M$ 上の $\operatorname{Fn}(\kappa \times \omega, 2)$ のジェネリックとします。 $M[G]$ の各 $x \subseteq \omega$ が、$M$ 上の一部の Cohen 実数 $c \in M[G]$ の $M[c]$ にあることを示します。
:::

::: exercise exr:cnch-aleph-omega-one {level=3}
$M$ で GCH が true であるとします。また、$\alpha < \omega_1^M$ を持つ $\omega_\alpha^M$ の上限である $\kappa = \omega_{\omega_1}^M$ とします。

1. $M$ で $\kappa^{\aleph_0} = \kappa$ を表示します。 @prop:cof-gch-powers を $\kappa$ に使用しないでください。関数 $\omega \to \kappa$ の範囲がどこにあるかを尋ねます。
2. 結論: ZF に一貫性がある場合、$2^{\aleph_0} = \aleph_{\omega_1}$ を含む ZFC にも一貫性があります。したがって、連続体は単数基数になる可能性があります。
3. $\operatorname{Fn}(\kappa \times \omega, 2)$ の $G$ ジェネリックに対して、$2^{\aleph_1} = \aleph_{\omega_1 + 1}$ が $M[G]$ で true であることを示します。
:::

::: exercise exr:cnch-linear-order {level=4 source=halpernlevy1971}
ハルパーンとレヴィは、$N$ において、各ブール代数には主要なイデアルがあることを証明しました。彼らの証明は長いので、私たちはそれを示しません。 ZF では、素イデアル定理は、各セットが線形順序を持つことを意味します。この演習では、$N$ の最後のステートメントを直接証明します。 @sec:cnch-symmetricという表記を使用しております。有限の $E \subseteq \omega$ の場合、$p \restriction E$ を $E$ の行の条件 $p$ の一部とします。

1. $E$ を $\bar{\tau}$ のすべての名前のサポートとします。 $p \Vdash_N \varphi(\bar{\tau})$ が $p \restriction E \Vdash_N \varphi(\bar{\tau})$ を暗黙的に示すことを示します。
2. $x \in N$ を、$E_1$ をサポートする $\mathrm{HS}$ 内の名前の値、および $E_2$ をサポートする名前の値とする。 $x$ が $E_1 \cap E_2$ をサポートする $\mathrm{HS}$ の名前の値であることを示します。したがって、$x$ という名前をサポートする最小有限集合 $e(x)$ が存在します。
3. $X \in N$ にしましょう。 2 つのプロパティを持つ順序数 $\alpha$ と関数 $K \in N$ を見つけます。 $K$ の引数は $(s, \xi)$ のペアです。ここで、$s$ は、$A$ と $\xi < \alpha$ の異なる要素の有限シーケンスです。各 $x \in X$ および $x$ という名前の各サポート $E$ には、$K(s, \xi) = x$ を持つ引数 $(s, \xi)$ があり、$s$ の項は $a_n$ と $n \in E$ の行になります。
4. $N$ には、$X$ から $A^{< \omega} \times \alpha$ への 1 対 1 関数があることを示します。ここで、$A^{< \omega}$ は、$A$ の有限シーケンスのセットです。 $X$ は $N$ に線形順序があると結論付けます。
5. これが @thm:cnch-no-choice と矛盾しないのはなぜですか?
:::

::: exercise exr:cnch-largest {level=2 compute=true}
`examples/F9/cohen` パッケージを使用するか、独自のプログラムを作成します。

1. $3, 4, 5, 6$ および $7$ 点で 3 つのメンバーからなるΔシステムを持たないペアの最大ファミリーのサイズを見つけます。また、$4$、$5$、および $6$ 点でのトリプルについても同じです。
2. $6$ ポイントのトリプルの場合、数値は $20$ より小さくなります。その理由を説明してください。次に、@ex:cnch-twenty 内の $20$ トリプルのファミリーを確認し、その $12$ ポイント上の他のトリプルが 2 つのメンバーを持つ Δ システムを作成していることを確認します。
:::

::: exercise exr:cnch-lean {level=2 lean=true}
ペアの有限Δ系補題をLeanで証明します。`F : Finset (Finset ℕ)` に少なくとも 7 つのメンバーがあり、各メンバーに 2 つの要素がある場合、`F` には 3 つの異なるメンバー `A`、`B`、`C` と `A ∩ B = A ∩ C` および `A ∩ B = B ∩ C` があります。 @sec:cnch-delta-system の冒頭の証明に従ってください。
:::

## それについて話してください

- *友達に説明してください* 可算集合 $M[G]$ には「$\aleph_2$ 実数」が含まれています。 「強制法」という言葉を使わずに、これが何を意味するのか説明してください。
- CH は現在解決済みですか、オープンですか、それとも悪い質問ですか?回答ごとに 1 つの引数を収集します。
- *教えてください。* 各カードに $1$ から $6$ までの 2 つの異なる数字を書きます。カードは 2 回書きません。 1 つの数字を共有する、またはペアごとに素である 3 枚のカードを保証するカードは何枚ありますか?グループに 2 つの三角形を見つけてもらいます。
- プロジェクト: $4$ 行と $20$ 列を含むテーブルを描画します。コイントスでそれを埋め、行の各ペアで最初の列に差を付けます。すべての行が異なることを確認するには、テーブルのエントリがいくつ必要ですか?
