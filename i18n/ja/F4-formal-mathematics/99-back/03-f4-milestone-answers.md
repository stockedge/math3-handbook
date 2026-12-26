---
title: マイルストーンチェックの答え
---

これらは @sec:f4-milestone-check に対する答えです。Leanの答えは本のピンでチェックされました。各回答の後で、もう一度読むセクションの名前を括弧内に示します。Leanが受け入れるもう一つの証拠も正しい。

## 言語

1. インフォビューには、コンテキスト `x : ℕ` と `hx : x > 0` が表示され、次に回転式改札口とターゲット `⊢ x ≠ 0` が表示されます。戦術 `intro` は、証明項に `fun` を書き込み、名前ごとに 1 つの `fun` を書き込みます。 (@sec:ide-infoview および @sec:tac-basic。)
2. `ℕ` の加算は 2 番目の引数の再帰によって定義されるため、`n + 0` は `n` に計算され、両者は定義上等しいです。 `n` は変数であり、再帰ではそれをステップ実行できないため、項 `0 + n` は計算されません。したがって、`0 + n = n` は `Nat.zero_add` と同様に帰納法による証明が必要です。 (@sec:typ-recursion および @sec:typ-defeq。)
3. タイプ `¬p` は `p → False` です。 `p → ¬¬p` の項証明は `fun hp hnp => hnp hp` です。証明 `hp : p` と証明 `hnp : p → False` を受け取り、`hnp` を `hp` に適用して、`False` の項を取得します。 (@sec:typ-propositions および @sec:tac-terms。)
4. ここに2つの証拠があります。

「」痩せた
例: ∀ (p q : Prop), p ∧ q → q ∧ p := by
イントロpqh
⟨hp, hq⟩ := h を取得します
正確な⟨HQ、HP⟩

例: ∀ (p q : Prop)、p ∧ q → q ∧ p :=
楽しい _ _ ⟨hp、本社⟩ => ⟨hq、hp⟩
    ```

用語は戦術を構築するための証明用語であり、手書きで書かれています。 (@sec:tac-basic、@sec:tac-terms、@sec:tac-translate。)
5. バンドルされた線形マップは、2 つの法則の機能と証明を保持する構造の 1 つの値です。 Mathlib は、頻繁に作成するマップをバンドルします。次に、`f.comp g` と `f + g` は、ライブラリ内で一度作成された証明を使用して再びバンドルされたマップになり、バンドルされていない形式では 2 つ必要な補題が 1 つの引数を取ります。引数 `[Module K V]` は、インスタンス検索によってクラス `Module K V` のインスタンスを見つけるように Lean に要求します。 (@sec:cls-subtypes、@sec:cls-classes、@sec:cls-search。)

## 図書館

6. 名前は `le_of_lt` と `add_comm` です。結論が最初にあり、次に `_of_` と仮説が続きます。 `h.le` という用語は `LT.lt.le h` を表します。 `h` の型の先頭は `LT.lt` であるため、ドット表記は `LT.lt` 名前空間で `le` を探し、Mathlib はそこに `le_of_lt` を `LT.lt.le` という名前で配置します。 (@sec:mlib-naming および @sec:mlib-namespaces。)
7. クエリ `⊢ ?f '' (?s ∪ ?t) = ?f '' ?s ∪ ?f '' ?t` は、すべての場所で同じマップと同じセットを使用して、この結論を求めます。その答えの中には `Set.image_union` があります。プロジェクト内の `#check` で名前を確認してください。 (@sec:srch-pattern および @sec:srch-guess。)
8. これらの戦術により5つのゴールが決まります。 (@sec:auto-numbers、@sec:auto-algebra、@sec:auto-inequalities。)
1. `ring`、可換リングでは両側が同じ正規形を持つため。
2. `omega`。`ℕ` の減算を知っています。
3.`linarith`。
4.`norm_num`。
5.`positivity`。
9. 無効化されたゴールは $x + y \ge 5$ です。 $1$ と $2 - x \ge 0$、$1$ と $3 - y > 0$、および $1$ と $x + y - 5 \ge 0$ を加算します。合計は$0 > 0$となり、矛盾しています。したがって、係数は $1$、$1$、$1$ となります。 (@sec:auto-inequalities.)
10. プリイメージは `f x` のメンバーシップによって定義されるため、メンバーシップの両側は同じ 2 つのプルーフのペアになります。

「」痩せた
例 {α β : Type*} (f : α → β) (s t : Set β) :
        f ⁻¹' (s ∩ t) = f ⁻¹' s ∩ f ⁻¹' t := by
外部x
コンストラクター
・イントロｈ
正確な ⟨h.1、h.2⟩
· リントロ⟨hs、ht⟩
正確な ⟨hs、ht⟩
    ```

(@sec:sfq-sets および @sec:sfq-images。)
11. Lean は、関数が 2 つの関連する要素に同じ値を持つという証明を求めます。これがないと、クラスの値はクラスから選択した要素に依存し、関数が適切に定義されなくなります。 `Quotient.sound` は、Leanの 3 つの公理の 1 つである `Quot.sound` から来ています。 (@sec:sfq-quotients および @sec:tac-kernel。)

## 形式化された章

12. `V` には無限次元の積 `K × (ℕ → K)` を、`T` には 2 番目の因子への射影を考えます。 Mathlib では、`Module.finrank` は無限次元の空間を表す $0$ です。カーネル `K × {0}` には `finrank` $1$ があり、イメージ `ℕ → K` には `finrank` $0$ があり、`V` には `finrank` $0$ があるため、ステートメントには $0 = 1 + 0$ と表示されます。チェッカーは、証明が `sorry` (真または偽) である各ステートメントを受け入れます。ステートメントを A1 と比較する読者だけが間違いを見つけます。 (@sec:fla-plan および @sec:fla-dimension。)
13. Mathlib の定理は `finrank (range T) + finrank (ker T) = 3` を与えます。画像は `Fin 2 → ℝ` の部分空間であるため、`Submodule.finrank_le` はその `finrank` を 2 で制限します。その後、`omega` が終了します。

「」痩せた
例 (T : (フィン 3 → ℝ) →ₗ[ℝ] (フィン 2 → ℝ)) :
1 ≤ Module.finrank ℝ (LinearMap.ker T) := by
h := LinearMap.finrank_range_add_finrank_ker T を持っています
h2 := Submodule.finrank_le (LinearMap.range T) を持っています
h h2 の simp のみ [Module.finrank_fin_fun]
オメガ
    ```

したがって、カーネルはゼロではなく、$\mathbb{R}^3$ から $\mathbb{R}^2$ への線形マップは単射的ではありません。 (@sec:fla-rank-nullity および @sec:fla-corollaries。)

## 大規模プロジェクト

14. 1 つのトポロジー順序は A、B、C、D、E です。ノード C は A のみを使用するため準備が整い、A が証明されます。ノード D と E は、D が C を使用し、E が D を使用するため、準備ができていません。したがって、準備ができているノードは 1 つだけで、現在作業できるのは 1 人だけです。 C が証明されたら、D の準備が整います。 (@sec:blue-blueprint.)
15. この属性は、宣言をハンドブックのラベル `thm:fla-rank-nullity` に結び付け、ラベルの形式が `kind:slug` であることを確認します。 `bookexport` は、ラベル、名前、ファイル、行、ステートメント、公理、種類、ステータスを含むエントリを書き込みます。 `checkaxioms` は、`propext`、`Classical.choice`、および `Quot.sound` のみを受け入れます。証明内の `sorry` は `sorryAx` を追加し、`native_decide` による証明はコンパイラを信頼する公理を追加します。それらのそれぞれにより、`checkaxioms` は定理を拒否します。 (@sec:m3l-attribute および @sec:m3l-checks。)
