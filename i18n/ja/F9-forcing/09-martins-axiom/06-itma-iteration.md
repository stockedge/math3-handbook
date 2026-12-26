---
title: 多くのステップ
---

2つのステップが1つのステップです。したがって、3 つのステップは 1 つのステップであり、それぞれのステップ数は有限です。 Martin の公理のモデルの場合、$\kappa \ge \aleph_2$ を伴う $\kappa$ ステップが必要ですが、問題は極限で何をするかです。 ZFC の可算推移モデル $M$ を使用します。

## 有限サポートによる反復

長い反復の条件は関数です。値 $p(\beta)$ は、$p$ がステップ $\beta$ について示すものです。これは名前であり、$\beta$ より前の $p$ の部分は、この名前がそのステップのポーズセットの要素であることを認識します。

::: definition def:itma-iteration (有限サポートによる反復強制)
$\delta$ を $M$ の順序数とします。 *有限サポート* を備えた長さ $\delta$ の **反復強制法** は、$M$ 内の 2 つのシーケンス $(\mathbb{P}_\alpha)_{\alpha \le \delta}$ および $(\dot{\mathbb{Q}}_\beta)_{\beta < \delta}$ で構成されます。 $\alpha \le \delta$ の場合、$\mathbb{P}_\alpha$ は強制法ポーズセットであり、その要素はドメイン $\alpha$ を持つ関数です。 $\beta < \delta$ の場合、$\dot{\mathbb{Q}}_\beta$ はポーズセットの $\mathbb{P}_\beta$ 名で、その順序の名前は $\dot{\le}_\beta$、最大の要素の名前は $\dot{\mathbb{1}}_\beta \in \operatorname{dom}(\dot{\mathbb{Q}}_\beta)$ です。次の規則が当てはまります。

1. $\mathbb{P}_0 = \{\emptyset\}$。
2. $\beta + 1$ 上の関数 $p$ は、$p \restriction \beta \in \mathbb{P}_\beta$、$p(\beta) \in \operatorname{dom}(\dot{\mathbb{Q}}_\beta)$、および $p \restriction \beta \Vdash p(\beta) \in \dot{\mathbb{Q}}_\beta$ の場合に限り、$\mathbb{P}_{\beta + 1}$ に含まれます。
3. $\alpha$ が制限である場合、$\alpha$ 上の関数 $p$ は、各 $\beta < \alpha$ に $p \restriction \beta \in \mathbb{P}_\beta$ があり、有限個を除くすべての $\beta < \alpha$ に $p(\beta) = \dot{\mathbb{1}}_\beta$ がある場合に限り、$\mathbb{P}_\alpha$ に含まれます。
4. $p, p' \in \mathbb{P}_\alpha$ の場合、次の場合にのみ $p' \le p$ があります。
$$ p' \restriction \beta \Vdash p'(\beta) \mathrel{\dot{\le}_\beta} p(\beta) \quad \text{for each } \beta < \alpha . $$ {#eq:itma-iteration-order}

$p$ の *サポート* は、セット $\operatorname{supp}(p) = \{\beta : p(\beta) \ne \dot{\mathbb{1}}_\beta\}$ です。 $\mathbb{P}_\delta$ を $\dot{\mathbb{Q}}_\beta$ の **有限サポート反復**とも呼びます。
:::

帰納法により、すべてのサポートは有限です。名前のリスト $\dot{\mathbb{Q}}_\beta$ は再帰によって反復を決定し、$\dot{\mathbb{Q}}_\beta$ は $\mathbb{P}_\beta$ に依存する可能性があります。ルール 2 により、マップ $p \mapsto (p \restriction \beta, p(\beta))$ は $\mathbb{P}_{\beta + 1}$ から $\mathbb{P}_\beta * \dot{\mathbb{Q}}_\beta$ への同型写像です。

::: example ex:itma-cohen-iteration (古いポーズセットが新しい形に)
各 $\dot{\mathbb{Q}}_\beta$ を $\operatorname{Fn}(\omega, 2)$ のチェック名とし、$\delta = \kappa$ を基数とします。 $\mathbb{P}_\kappa$ の条件 $p$ は、$p(\beta) = \check{s}_\beta$ と $s_\beta \in \operatorname{Fn}(\omega, 2)$ を持つ関数であり、有限個の $s_\beta$ のみが空ではありません。 $s(\beta, n) = s_\beta(n)$ を設定すると、$s$ は $\kappa \times \omega$ から $2$ までの有限部分関数になります。したがって、$\mathbb{P}_\kappa$ は、第 6 章のポーズセットである $\operatorname{Fn}(\kappa \times \omega, 2)$ と同型です。
:::

## 制限事項

反復に関して必要なのは 1 つの補題にあります。 $\beta \le \alpha$ および $p \in \mathbb{P}_\beta$ の場合、$i_{\beta\alpha}(p)$ を、$\beta \le \gamma < \alpha$ の値 $\dot{\mathbb{1}}_\gamma$ によって $p$ を拡張する $\alpha$ 上の関数とします。

::: lemma lem:itma-restriction (制限と延長)
$\beta \le \alpha \le \delta$ にしましょう。

1. $p \in \mathbb{P}_\alpha$ と $r \in \mathbb{P}_\beta$ を $r \le p \restriction \beta$ にします。次に、$\beta$ の $r$ および残りの $\alpha$ の $p$ である関数は、$p$ を拡張する $\mathbb{P}_\alpha$ の条件になります。
2. $p, p' \in \mathbb{P}_\alpha$ にしましょう。 $p \restriction \beta$ と $p' \restriction \beta$ が $\mathbb{P}_\beta$ と $\operatorname{supp}(p) \cap \operatorname{supp}(p') \subseteq \beta$ で互換性がある場合、$p$ と $p'$ は互換性があります。
3. マップ $i_{\beta\alpha}: \mathbb{P}_\beta \to \mathbb{P}_\alpha$ は完全な埋め込みです。
4. $G$ を $M$ ではなく $\mathbb{P}_\alpha$ でジェネリックにします。次に、$G_\beta = \{p \restriction \beta : p \in G\}$ は、$M$ ではなく $\mathbb{P}_\beta$ で汎用です。 $p \in \mathbb{P}_\beta$ の場合、$i_{\beta\alpha}(p) \in G$ の場合に限り、$p \in G_\beta$ があります。そして$M[G_\beta] \subseteq M[G]$。
:::

::: proof
*パート 2.* $r$ を $p \restriction \beta$ と $p' \restriction \beta$ の共通拡張子とします。 $q$ を $\beta$ の $r$ とします。 $\beta \le \gamma < \alpha$ の場合、$\gamma \in \operatorname{supp}(p)$ の場合は $q(\gamma) = p(\gamma)$、そうでない場合は $q(\gamma) = p'(\gamma)$ にします。 $\gamma$ に対する帰納法により、$q \restriction \gamma$ は、$\beta \le \gamma \le \alpha$ に対して $p \restriction \gamma$ および $p' \restriction \gamma$ より下の条件であることを示します。 $\gamma = \beta$ の場合は、$r$ を選択します。 $q$ のサポートは有限であるため、制限では前の手順に従います。 $\gamma$ にも当てはまります。次に、$q \restriction \gamma$ は、$p(\gamma)$ と $p'(\gamma)$ を $\dot{\mathbb{Q}}_\gamma$ に強制法します。 2 つのうち少なくとも 1 つは $\dot{\mathbb{1}}_\gamma$ で、もう 1 つは $q(\gamma)$ です。したがって、$q \restriction \gamma$ は、$q(\gamma)$ が両方よりも下であることを強制法し、ステートメントは $\gamma + 1$ に当てはまります。

*パート 1.* これは、$p' = i_{\beta\alpha}(r)$ のパート 2 の構築です。

*パート 3.* @eq:itma-iteration-order により、マップは順序を維持します。 $q$ が $i_{\beta\alpha}(p)$ および $i_{\beta\alpha}(p')$ の共通拡張である場合、$q \restriction \beta$ は $p$ および $p'$ を拡張します。 $q \in \mathbb{P}_\alpha$にしましょう。 $q \restriction \beta$ は $q$ の縮小です。$r \le q \restriction \beta$ の場合、パート 1 の条件は $q$ と $i_{\beta\alpha}(r)$ を拡張します。

*パート 4.* @lem:fpos-dense-embedding のパート 1 により、セット $G' = \{p \in \mathbb{P}_\beta : i_{\beta\alpha}(p) \in G\}$ は $M$ ではなく $\mathbb{P}_\beta$ で汎用になります。 $p \in G'$ の場合、$p$ は $i_{\beta\alpha}(p) \in G$ の制限となります。 $q \in G$なら$q \le i_{\beta\alpha}(q \restriction \beta)$、つまり$q \restriction \beta \in G'$。したがって、$G' = G_\beta$。このセットは $M[G]$ で、@thm:fnam-extension は $M[G_\beta] \subseteq M[G]$ になります。
:::

したがって、$\mathbb{P}_\delta$ 上の汎用フィルター $G$ は、モデルの塔を提供します。
$$ M = M[G_0] \subseteq M[G_1] \subseteq \dots \subseteq M[G_\beta] \subseteq M[G_{\beta + 1}] \subseteq \dots \subseteq M[G_\delta] . $$ {#eq:itma-タワー}
@thm:itma-two-step により、$M[G_{\beta + 1}] = M[G_\beta][H_\beta]$ が得られます。ここで、$H_\beta$ は、$M[G_\beta]$ に対する $\dot{\mathbb{Q}}_\beta$ の値の総称です。これは、$p \in G$ の値 $p(\beta)_{G_\beta}$ で構成されます。 @fig:itma-iteration はタワーを示しています。

::: figure fig:itma-iteration {fig=f9-itma-iteration width=0.95}
通常の長さ $\kappa$ の反復モデルのタワー。 $M[G_\beta]$ から $M[G_{\beta + 1}]$ へのステップでは、フィルター $H_\beta$ が追加されます。最終モデルの実質は、すでにいくつかの以前のモデルにあります。
:::

## チェーンの状態

::: theorem thm:itma-ccc-iteration (有限サポート反復の ccc)
$\mathbb{P}_\delta$ を、名前 $\dot{\mathbb{Q}}_\beta$ の $M$ における有限サポート反復とする。各 $\beta < \delta$ について、$\mathbb{P}_\beta$ の最大の要素により、$\dot{\mathbb{Q}}_\beta$ に ccc が強制法されるとします。次に、$\mathbb{P}_\alpha$ は、各 $\alpha \le \delta$ の $M$ に ccc を持ちます。
:::

::: proof
$M$ の $\alpha$ では帰納法を使用します。ポセット $\mathbb{P}_0$ には 1 つの要素があります。 $\mathbb{P}_{\beta + 1}$ は $\mathbb{P}_\beta * \dot{\mathbb{Q}}_\beta$ と同型であるため、後続ステップは @thm:itma-ccc-two-step です。

$\alpha$ を制限とし、$(p_\xi)_{\xi < \omega_1}$ を $\mathbb{P}_\alpha$ の条件群とします。そのうちの 2 つが互換性があることを示します。サポートは有限集合です。 @lem:cnch-delta-system によって、無数の $J \subseteq \omega_1$ と有限集合 $R$ が存在します。
$$ \operatorname{supp}(p_\xi) \cap \operatorname{supp}(p_\eta) = R \quad \text{for all } \xi \ne \eta \text{ in } J . $$
$R$ は有限で、$\alpha$ は極限であるため、$R \subseteq \beta$ を持つ $\beta < \alpha$ が存在します。帰納法仮説によると、$\mathbb{P}_\beta$ は ccc を持ちます。したがって、$J$ には $\xi \ne \eta$ があり、$p_\xi \restriction \beta$ と $p_\eta \restriction \beta$ は等しいか互換性があります。 @lem:itma-restriction のパート 2 により、条件 $p_\xi$ と $p_\eta$ は互換性があります。
:::

@fig:itma-support はリミットステップを示します。証明は、どのような共終性であっても、各極限について同じです。

::: figure fig:itma-support {fig=f9-itma-support width=0.95}
反復の 4 つの条件 (各行に 1 つ) とその有限サポート。支持体はΔ系を形成する。ルートは $\beta$ の下にあり、$\beta$ を超えると 2 つのサポートが一致しません。したがって、2 つの条件は、$\beta$ 以下の部分が互換性があるとすぐに互換性があります。
:::

## 実物は早めに登場

限界ステップでは、新しいセットが現れる可能性があります。モデル $M[G_\omega]$ は、一般にモデル $M[G_n]$ の和集合よりも大きくなります。実際、有限サポートを持つ $\omega$ 非自明ステップでは、常に新しい Cohen 実数 (@exr:itma-limit-cohen) が追加されます。長さに大きな共終性がある場合、これは最後のステップに悪影響を及ぼしません。

::: lemma lem:itma-reals-last-stage (小さいセットが早くから登場)
$\kappa$ を $M$ の非可算正則基数とします。 $\mathbb{P}_\kappa$ を、$M$ に ccc を持つ長さ $\kappa$ の有限サポート反復とし、$G$ を $M$ 上の $\mathbb{P}_\kappa$ 上の汎用とする。 $\mu < \kappa$ を順序数とし、$X \in M[G]$ を $\mu$ のサブセットとします。次に、$\alpha < \kappa$ の場合は $X \in M[G_\alpha]$ です。
:::

::: proof
By @prop:fnam-nice-names $X$ は素敵な名前の価値があります。これは、アンチチェーンの $M$ 内のシーケンス $(C_\xi)_{\xi < \mu}$ によって与えられます。
$$ X = \{\xi < \mu : G \cap C_\xi \ne \emptyset\} . $$ {#eq:itma-nice-value}
$M$で作業します。各 $C_\xi$ は可算であり、その中の各条件には有限のサポートがあります。したがって、これらすべてのサポートの和集合 $S$ には、最大でも $\max(|\mu|, \aleph_0) < \kappa$ 要素 (@thm:crd-union-bound) が含まれます。 $\kappa$ は正規であるため、集合 $S \subseteq \kappa$ はいくつかの $\alpha < \kappa$ (@lem:cof-bounded) によって制限されます。

$p \in C_\xi$ にしましょう。 $p$ のサポートは $\alpha$ に含まれているため、$p = i_{\alpha\kappa}(p \restriction \alpha)$ になります。 @lem:itma-restriction のパート 4 では、$p \restriction \alpha \in G_\alpha$ の場合に限り、$p \in G$ になります。したがって、$X$ は、一部の $p \in C_\xi$ の $p \restriction \alpha \in G_\alpha$ など、すべての $\xi < \mu$ のセットです。このセットは$M[G_\alpha]$です。
:::

$\mu = \omega$ の場合、これは、最後のモデルの各実数が以前のモデルにあることを示します。次のセクションでは、$\kappa$ 未満のサイズのポーズセットのコードに補題を使用します。一般に、$G$ 自体など、大きなセットの場合は false です。

::: check chk:itma-iteration
1. @ex:itma-cohen-iteration では、$p$ を部分関数 $\{((0, 3), 1), ((5, 0), 0), ((5, 2), 1)\}$ の条件とします。 $\operatorname{supp}(p)$、$p \restriction 5$とは何ですか?
2. @thm:itma-ccc-iteration の証明は、$\alpha$ が限界であることをどこで使用しますか?
3. 小さな集合に関する補題が長さ $\omega$ に対して偽であるのはなぜですか?証明の中で、$\kappa$ が正則で数えられない場所を見てください。
4. $p \in \mathbb{P}_\alpha$を$\operatorname{supp}(p) \subseteq \beta$にしましょう。なぜ$p = i_{\beta\alpha}(p \restriction \beta)$なのか？
:::
